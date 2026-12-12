package httpapi

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"roomies/internal/http/api"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// checkedItemsVisible is how long checked items stay on the list.
const checkedItemsVisible = 24 * time.Hour

// GetShoppingList implements GET /households/{hid}/shopping.
func (s *Server) GetShoppingList(ctx context.Context, req api.GetShoppingListRequestObject) (api.GetShoppingListResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListShoppingItems(ctx, db.ListShoppingItemsParams{
		HouseholdID: req.Hid, CheckedAfter: a.now.Add(-checkedItemsVisible),
	})
	if err != nil {
		return nil, err
	}
	suggestions, err := s.store.ListShoppingSuggestions(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	res := api.GetShoppingList200JSONResponse{Items: make([]api.ShoppingItem, len(rows)), Suggestions: suggestions}
	for i, r := range rows {
		res.Items[i] = toShoppingItem(r)
	}
	return res, nil
}

// AddShoppingItem implements POST /households/{hid}/shopping.
func (s *Server) AddShoppingItem(ctx context.Context, req api.AddShoppingItemRequestObject) (api.AddShoppingItemResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	name, err := cleanText("name", req.Body.Name, 80)
	if err != nil {
		return nil, err
	}
	quantity, err := cleanQuantity(patchNull(nil, req.Body.Quantity))
	if err != nil {
		return nil, err
	}
	item, err := s.store.CreateShoppingItem(ctx, db.CreateShoppingItemParams{
		ID: store.NewID(), HouseholdID: req.Hid, Name: name, Quantity: quantity, AddedBy: a.member.ID, AddedAt: a.now,
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.ShoppingChanged, item.ID)
	return api.AddShoppingItem201JSONResponse(toShoppingItem(item)), nil
}

// UpdateShoppingItem implements PATCH /households/{hid}/shopping/{iid}.
func (s *Server) UpdateShoppingItem(ctx context.Context, req api.UpdateShoppingItemRequestObject) (api.UpdateShoppingItemResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	var item db.ShoppingItem
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		var err error
		item, err = q.LockShoppingItem(ctx, db.LockShoppingItemParams{ID: req.Iid, HouseholdID: req.Hid})
		if store.IsNotFound(err) {
			return errNotFound
		} else if err != nil {
			return err
		}
		if item.Name, err = cleanText("name", or(req.Body.Name, item.Name), 80); err != nil {
			return err
		}
		if item.Quantity, err = cleanQuantity(patchNull(item.Quantity, req.Body.Quantity)); err != nil {
			return err
		}
		// Checking twice keeps the first person and time.
		if checked := req.Body.Checked; checked != nil && *checked != (item.CheckedAt != nil) {
			item.CheckedAt, item.CheckedBy = nil, nil
			if *checked {
				item.CheckedAt, item.CheckedBy = &a.now, &a.member.ID
			}
		}
		item, err = q.UpdateShoppingItem(ctx, db.UpdateShoppingItemParams{
			ID: item.ID, Name: item.Name, Quantity: item.Quantity, CheckedBy: item.CheckedBy, CheckedAt: item.CheckedAt,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.ShoppingChanged, item.ID)
	return api.UpdateShoppingItem200JSONResponse(toShoppingItem(item)), nil
}

// DeleteShoppingItem implements DELETE /households/{hid}/shopping/{iid}.
func (s *Server) DeleteShoppingItem(ctx context.Context, req api.DeleteShoppingItemRequestObject) (api.DeleteShoppingItemResponseObject, error) {
	if _, err := s.access(ctx, req.Hid); err != nil {
		return nil, err
	}
	n, err := s.store.DeleteShoppingItem(ctx, db.DeleteShoppingItemParams{ID: req.Iid, HouseholdID: req.Hid})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNotFound
	}
	s.hub.Publish(req.Hid, realtime.ShoppingChanged, req.Iid)
	return api.DeleteShoppingItem204Response{}, nil
}

// cleanQuantity trims an optional quantity such as "2 l"; blank means none.
func cleanQuantity(q *string) (*string, error) {
	if q == nil || strings.TrimSpace(*q) == "" {
		return nil, nil
	}
	v := strings.TrimSpace(*q)
	if utf8.RuneCountInString(v) > 40 {
		return nil, invalid("quantity must have at most 40 characters")
	}
	return &v, nil
}

func toShoppingItem(i db.ShoppingItem) api.ShoppingItem {
	return api.ShoppingItem{
		Id: i.ID, Name: i.Name, Quantity: null(i.Quantity), AddedBy: i.AddedBy, AddedAt: i.AddedAt,
		CheckedBy: null(i.CheckedBy), CheckedAt: null(i.CheckedAt),
	}
}
