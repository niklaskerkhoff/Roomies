package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"roomies/internal/http/api"
	"roomies/internal/points"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// fulfilledVouchersVisible is how long fulfilled vouchers stay in the list.
const fulfilledVouchersVisible = 30 * 24 * time.Hour

// addPoints writes a ledger entry; it does nothing for 0 points.
func addPoints(ctx context.Context, q *db.Queries, a access, member uuid.UUID, delta int32, reason string, ref uuid.UUID) error {
	if delta == 0 {
		return nil
	}
	return q.AddPoints(ctx, db.AddPointsParams{
		ID: store.NewID(), HouseholdID: a.household.ID, MembershipID: member, Delta: delta, Reason: reason, RefID: &ref, CreatedAt: a.now,
	})
}

// GetPoints implements GET /households/{hid}/points.
func (s *Server) GetPoints(ctx context.Context, req api.GetPointsRequestObject) (api.GetPointsResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	balances, err := s.store.ListPoints(ctx, db.ListPointsParams{HouseholdID: req.Hid, Today: a.today.Time()})
	if err != nil {
		return nil, err
	}
	ledger, err := s.store.ListLedger(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	res := api.GetPoints200JSONResponse{Balances: make([]api.PointsBalance, len(balances)), Ledger: make([]api.LedgerEntry, len(ledger))}
	for i, b := range balances {
		res.Balances[i] = api.PointsBalance{MemberId: b.MembershipID, Points: int(b.Points)}
	}
	for i, r := range ledger {
		l := r.PointsLedger
		res.Ledger[i] = api.LedgerEntry{
			Id: l.ID, MemberId: l.MembershipID, Delta: int(l.Delta), Reason: api.LedgerEntryReason(l.Reason), Title: r.Title, CreatedAt: l.CreatedAt,
		}
	}
	return res, nil
}

// ListShopItems implements GET /households/{hid}/shop.
func (s *Server) ListShopItems(ctx context.Context, req api.ListShopItemsRequestObject) (api.ListShopItemsResponseObject, error) {
	if _, err := s.access(ctx, req.Hid); err != nil {
		return nil, err
	}
	rows, err := s.store.ListShopItems(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	res := make(api.ListShopItems200JSONResponse, len(rows))
	for i, r := range rows {
		res[i] = toShopItem(r)
	}
	return res, nil
}

// CreateShopItem implements POST /households/{hid}/shop.
func (s *Server) CreateShopItem(ctx context.Context, req api.CreateShopItemRequestObject) (api.CreateShopItemResponseObject, error) {
	if _, err := s.access(ctx, req.Hid); err != nil {
		return nil, err
	}
	b := req.Body
	item, err := cleanShopItem(db.ShopItem{
		Title: b.Title, Description: or(b.Description, ""), Cost: *toInt32(&b.Cost), PayFulfiller: or(b.PayFulfiller, true),
	})
	if err != nil {
		return nil, err
	}
	item, err = s.store.CreateShopItem(ctx, db.CreateShopItemParams{
		ID: store.NewID(), HouseholdID: req.Hid, Title: item.Title, Description: item.Description, Cost: item.Cost, PayFulfiller: item.PayFulfiller,
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.ShopChanged, item.ID)
	return api.CreateShopItem201JSONResponse(toShopItem(item)), nil
}

// UpdateShopItem implements PATCH /households/{hid}/shop/{sid}.
func (s *Server) UpdateShopItem(ctx context.Context, req api.UpdateShopItemRequestObject) (api.UpdateShopItemResponseObject, error) {
	if _, err := s.adminAccess(ctx, req.Hid); err != nil {
		return nil, err
	}
	b := req.Body
	var item db.ShopItem
	err := s.store.InTx(ctx, func(q *db.Queries) error {
		var err error
		if item, err = lockShopItem(ctx, q, req.Sid, req.Hid); err != nil {
			return err
		}
		item.Title = or(b.Title, item.Title)
		item.Description = or(b.Description, item.Description)
		if b.Cost != nil {
			item.Cost = *toInt32(b.Cost)
		}
		item.PayFulfiller = or(b.PayFulfiller, item.PayFulfiller)
		item.Active = or(b.Active, item.Active)
		if item, err = cleanShopItem(item); err != nil {
			return err
		}
		item, err = q.UpdateShopItem(ctx, db.UpdateShopItemParams{
			ID: item.ID, Title: item.Title, Description: item.Description, Cost: item.Cost, PayFulfiller: item.PayFulfiller, Active: item.Active,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.ShopChanged, item.ID)
	return api.UpdateShopItem200JSONResponse(toShopItem(item)), nil
}

// DeleteShopItem implements DELETE /households/{hid}/shop/{sid}.
func (s *Server) DeleteShopItem(ctx context.Context, req api.DeleteShopItemRequestObject) (api.DeleteShopItemResponseObject, error) {
	if _, err := s.adminAccess(ctx, req.Hid); err != nil {
		return nil, err
	}
	n, err := s.store.DeleteShopItem(ctx, db.DeleteShopItemParams{ID: req.Sid, HouseholdID: req.Hid})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNotFound
	}
	s.hub.Publish(req.Hid, realtime.ShopChanged, req.Sid)
	return api.DeleteShopItem204Response{}, nil
}

// BuyShopItem implements POST /households/{hid}/shop/{sid}/buy.
func (s *Server) BuyShopItem(ctx context.Context, req api.BuyShopItemRequestObject) (api.BuyShopItemResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	var voucher db.Voucher
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		item, err := lockShopItem(ctx, q, req.Sid, req.Hid)
		if err != nil {
			return err
		}
		if !item.Active {
			return newProblem(http.StatusConflict, "shop_item_inactive")
		}
		if err := q.LockMembership(ctx, a.member.ID); err != nil {
			return err
		}
		balance, err := q.GetPoints(ctx, a.member.ID)
		if err != nil {
			return err
		}
		if balance < int64(item.Cost) {
			return newProblem(http.StatusConflict, "insufficient_points")
		}
		voucher, err = q.CreateVoucher(ctx, db.CreateVoucherParams{
			ID: store.NewID(), HouseholdID: req.Hid, ShopItemID: &item.ID, Title: item.Title, Cost: item.Cost,
			PayFulfiller: item.PayFulfiller, OwnerMembershipID: a.member.ID, PurchasedAt: a.now,
		})
		if err != nil {
			return err
		}
		return addPoints(ctx, q, a, a.member.ID, -item.Cost, points.ReasonPurchase, voucher.ID)
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.VoucherChanged, voucher.ID)
	s.hub.Publish(req.Hid, realtime.PointsChanged, a.member.ID)
	return api.BuyShopItem201JSONResponse(toVoucher(voucher)), nil
}

// ListVouchers implements GET /households/{hid}/vouchers.
func (s *Server) ListVouchers(ctx context.Context, req api.ListVouchersRequestObject) (api.ListVouchersResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListVouchers(ctx, db.ListVouchersParams{
		HouseholdID: req.Hid, Today: a.today.Time(), FulfilledAfter: a.now.Add(-fulfilledVouchersVisible),
	})
	if err != nil {
		return nil, err
	}
	res := make(api.ListVouchers200JSONResponse, len(rows))
	for i, r := range rows {
		res[i] = toVoucher(r)
	}
	return res, nil
}

// RedeemVoucher implements POST /households/{hid}/vouchers/{vid}/redeem.
func (s *Server) RedeemVoucher(ctx context.Context, req api.RedeemVoucherRequestObject) (api.RedeemVoucherResponseObject, error) {
	v, err := s.moveVoucher(ctx, req.Hid, req.Vid, points.Redeemed)
	return api.RedeemVoucher200JSONResponse(v), err
}

// FulfillVoucher implements POST /households/{hid}/vouchers/{vid}/fulfill.
func (s *Server) FulfillVoucher(ctx context.Context, req api.FulfillVoucherRequestObject) (api.FulfillVoucherResponseObject, error) {
	v, err := s.moveVoucher(ctx, req.Hid, req.Vid, points.Fulfilled)
	return api.FulfillVoucher200JSONResponse(v), err
}

// CancelVoucher implements POST /households/{hid}/vouchers/{vid}/cancel.
func (s *Server) CancelVoucher(ctx context.Context, req api.CancelVoucherRequestObject) (api.CancelVoucherResponseObject, error) {
	v, err := s.moveVoucher(ctx, req.Hid, req.Vid, points.Cancelled)
	return api.CancelVoucher200JSONResponse(v), err
}

// moveVoucher changes the status of a voucher and books the points that go with it.
func (s *Server) moveVoucher(ctx context.Context, householdID, voucherID uuid.UUID, to points.Status) (api.Voucher, error) {
	a, err := s.access(ctx, householdID)
	if err != nil {
		return api.Voucher{}, err
	}
	var v db.Voucher
	booked := false
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		var err error
		v, err = q.LockVoucher(ctx, db.LockVoucherParams{ID: voucherID, HouseholdID: householdID})
		if store.IsNotFound(err) {
			return errNotFound
		} else if err != nil {
			return err
		}
		err = points.CheckTransition(points.Status(v.Status), to, v.OwnerMembershipID, a.member.ID)
		switch {
		case errors.Is(err, points.ErrNotAllowed):
			return errForbidden
		case err != nil:
			return newProblem(http.StatusConflict, "voucher_status")
		}

		v.Status = string(to)
		switch to {
		case points.Redeemed:
			v.RedeemedAt = &a.now
		case points.Cancelled:
			booked = true
			err = addPoints(ctx, q, a, v.OwnerMembershipID, v.Cost, points.ReasonPurchase, v.ID)
		case points.Fulfilled:
			v.FulfilledAt, v.FulfilledBy = &a.now, &a.member.ID
			if v.PayFulfiller {
				booked = true
				err = addPoints(ctx, q, a, a.member.ID, v.Cost, points.ReasonVoucherFulfilled, v.ID)
			}
		}
		if err != nil {
			return err
		}
		v, err = q.UpdateVoucher(ctx, db.UpdateVoucherParams{
			ID: v.ID, Status: v.Status, RedeemedAt: v.RedeemedAt, FulfilledBy: v.FulfilledBy, FulfilledAt: v.FulfilledAt,
		})
		return err
	})
	if err != nil {
		return api.Voucher{}, err
	}
	s.hub.Publish(householdID, realtime.VoucherChanged, v.ID)
	s.notify.VoucherChanged(a.household, v, a.now)
	if booked {
		s.hub.Publish(householdID, realtime.PointsChanged, a.member.ID)
	}
	return toVoucher(v), nil
}

func lockShopItem(ctx context.Context, q *db.Queries, id, householdID uuid.UUID) (db.ShopItem, error) {
	item, err := q.LockShopItem(ctx, db.LockShopItemParams{ID: id, HouseholdID: householdID})
	if store.IsNotFound(err) {
		return item, errNotFound
	}
	return item, err
}

func cleanShopItem(i db.ShopItem) (db.ShopItem, error) {
	var err error
	if i.Title, err = cleanText("title", i.Title, 80); err != nil {
		return i, err
	}
	i.Description = strings.TrimSpace(i.Description)
	if utf8.RuneCountInString(i.Description) > 500 {
		return i, invalid("description must have at most 500 characters")
	}
	return i, inRange("cost", int(i.Cost), 1, 10000)
}

func toShopItem(i db.ShopItem) api.ShopItem {
	return api.ShopItem{Id: i.ID, Title: i.Title, Description: i.Description, Cost: int(i.Cost), PayFulfiller: i.PayFulfiller, Active: i.Active}
}

func toVoucher(v db.Voucher) api.Voucher {
	return api.Voucher{
		Id: v.ID, Title: v.Title, Cost: int(v.Cost), PayFulfiller: v.PayFulfiller, OwnerId: v.OwnerMembershipID, Status: api.VoucherStatus(v.Status),
		PurchasedAt: v.PurchasedAt, RedeemedAt: null(v.RedeemedAt), FulfilledBy: null(v.FulfilledBy), FulfilledAt: null(v.FulfilledAt),
	}
}
