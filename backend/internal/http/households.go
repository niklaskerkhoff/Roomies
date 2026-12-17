package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"roomies/internal/audit"
	"roomies/internal/http/api"
	"roomies/internal/ratelimit"
	"roomies/internal/realtime"
	"roomies/internal/schedule"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

const defaultTimezone = "Europe/Berlin"

// CreateHousehold implements POST /households.
func (s *Server) CreateHousehold(ctx context.Context, req api.CreateHouseholdRequestObject) (api.CreateHouseholdResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	name, err := cleanText("name", req.Body.Name, 60)
	if err != nil {
		return nil, err
	}
	tz := or(req.Body.Timezone, defaultTimezone)
	loc, err := loadTimezone(tz)
	if err != nil {
		return nil, err
	}
	id := store.NewID()
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := q.CreateHousehold(ctx, db.CreateHouseholdParams{ID: id, Name: name, Timezone: tz}); err != nil {
			return err
		}
		_, err := q.CreateMembership(ctx, db.CreateMembershipParams{
			ID: store.NewID(), HouseholdID: id, UserID: sess.user.ID, Role: "admin",
			JoinedAt: schedule.DayOf(s.now(), loc).Time(),
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	h, err := s.household(ctx, id)
	return api.CreateHousehold201JSONResponse(h), err
}

// GetHousehold implements GET /households/{hid}.
func (s *Server) GetHousehold(ctx context.Context, req api.GetHouseholdRequestObject) (api.GetHouseholdResponseObject, error) {
	h, err := s.household(ctx, req.Hid)
	return api.GetHousehold200JSONResponse(h), err
}

// UpdateHousehold implements PATCH /households/{hid}.
func (s *Server) UpdateHousehold(ctx context.Context, req api.UpdateHouseholdRequestObject) (api.UpdateHouseholdResponseObject, error) {
	a, err := s.adminAccess(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	name, err := cleanText("name", or(req.Body.Name, a.household.Name), 60)
	if err != nil {
		return nil, err
	}
	tz := or(req.Body.Timezone, a.household.Timezone)
	if _, err := loadTimezone(tz); err != nil {
		return nil, err
	}
	if _, err := s.store.UpdateHousehold(ctx, db.UpdateHouseholdParams{ID: req.Hid, Name: name, Timezone: tz}); err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.HouseholdChanged, req.Hid)
	h, err := s.household(ctx, req.Hid)
	return api.UpdateHousehold200JSONResponse(h), err
}

// household loads the overview for the current user.
func (s *Server) household(ctx context.Context, id uuid.UUID) (api.Household, error) {
	a, err := s.access(ctx, id)
	if err != nil {
		return api.Household{}, err
	}
	members, err := s.members(ctx, a)
	if err != nil {
		return api.Household{}, err
	}
	rooms, err := s.rooms(ctx, id)
	if err != nil {
		return api.Household{}, err
	}
	return api.Household{
		Id: id, Name: a.household.Name, Timezone: a.household.Timezone, Today: date(a.today.Time()), Members: members, Rooms: rooms,
	}, nil
}

func (s *Server) members(ctx context.Context, a access) ([]api.Member, error) {
	rows, err := s.store.ListMembers(ctx, a.household.ID)
	if err != nil {
		return nil, err
	}
	absences, err := s.store.ListAbsences(ctx, a.household.ID)
	if err != nil {
		return nil, err
	}
	members := make([]api.Member, len(rows))
	for i, r := range rows {
		character := nullable.NewNullNullable[api.CharacterConfig]()
		if r.Character != nil {
			var c api.CharacterConfig
			if err := json.Unmarshal(r.Character, &c); err != nil {
				return nil, err
			}
			character.Set(c)
		}
		m := r.Membership
		members[i] = api.Member{
			Id: m.ID, UserId: m.UserID, DisplayName: r.DisplayName, Role: api.Role(m.Role),
			JoinedAt: date(m.JoinedAt), LeftAt: null(datePtr(m.LeftAt)), Active: store.ActiveOn(m, a.today), Character: character,
			Absence: null(currentAbsence(absences, m.ID, a.today)),
		}
	}
	return members, nil
}

// UpdateMember implements PATCH /households/{hid}/members/{mid}.
func (s *Server) UpdateMember(ctx context.Context, req api.UpdateMemberRequestObject) (api.UpdateMemberResponseObject, error) {
	a, err := s.adminAccess(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		// Serializes membership changes, so that two admins cannot demote each other.
		if _, err := q.LockHousehold(ctx, req.Hid); err != nil {
			return err
		}
		m, err := q.GetMembership(ctx, db.GetMembershipParams{ID: req.Mid, HouseholdID: req.Hid})
		if store.IsNotFound(err) {
			return errNotFound
		} else if err != nil {
			return err
		}
		role := or(req.Body.Role, api.Role(m.Role))
		if !role.Valid() {
			return invalid("unknown role")
		}
		leftAt := timePtr(patchNull(datePtr(m.LeftAt), req.Body.LeftAt))
		if leftAt != nil && leftAt.Before(m.JoinedAt) {
			return invalid("leftAt must not be before joinedAt")
		}
		if req.Body.LeftAt.IsSpecified() {
			// The person already moved back in; their former stay is history.
			if later, err := q.HasLaterMembership(ctx, m.ID); err != nil {
				return err
			} else if later {
				return newProblem(http.StatusConflict, "membership_closed")
			}
		}
		if _, err := q.UpdateMembership(ctx, db.UpdateMembershipParams{ID: m.ID, Role: string(role), LeftAt: leftAt}); err != nil {
			return err
		}
		admins, err := q.CountPermanentAdmins(ctx, req.Hid)
		if err != nil {
			return err
		}
		if admins == 0 {
			return newProblem(http.StatusConflict, "last_admin")
		}
		return s.auditMember(ctx, q, a, m, role, leftAt)
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.MemberChanged, req.Mid)
	members, err := s.members(ctx, a)
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		if m.Id == req.Mid {
			return api.UpdateMember200JSONResponse(m), nil
		}
	}
	return nil, errNotFound
}

// auditMember records what an admin changed about a membership.
func (s *Server) auditMember(ctx context.Context, q *db.Queries, a access, m db.Membership, role api.Role, leftAt *time.Time) error {
	if string(role) != m.Role {
		details := map[string]any{"household": m.HouseholdID, "membership": m.ID, "from": m.Role, "to": role}
		if err := s.audit(ctx, q, audit.RoleChanged, a.user.ID, details); err != nil {
			return err
		}
	}
	if day := func(t *time.Time) string { return or(t, time.Time{}).Format(time.DateOnly) }; day(leftAt) != day(m.LeftAt) {
		details := map[string]any{"household": m.HouseholdID, "membership": m.ID, "leftAt": datePtr(leftAt)}
		return s.audit(ctx, q, audit.MoveOutChanged, a.user.ID, details)
	}
	return nil
}

// CreateInvite implements POST /households/{hid}/invites.
func (s *Server) CreateInvite(ctx context.Context, req api.CreateInviteRequestObject) (api.CreateInviteResponseObject, error) {
	a, err := s.adminAccess(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	days, maxUses := or(req.Body.ExpiresInDays, 7), or(req.Body.MaxUses, 10)
	if err := inRange("expiresInDays", days, 1, 30); err != nil {
		return nil, err
	}
	if err := inRange("maxUses", maxUses, 1, 50); err != nil {
		return nil, err
	}
	token, hash := s.tokens.New()
	expires := a.now.Add(time.Duration(days) * 24 * time.Hour)
	if err := s.store.CreateInvite(ctx, db.CreateInviteParams{
		ID: store.NewID(), HouseholdID: req.Hid, TokenHash: hash, CreatedBy: a.member.ID,
		ExpiresAt: expires, MaxUses: int32(maxUses),
	}); err != nil {
		return nil, err
	}
	return api.CreateInvite201JSONResponse{
		Token: token, Url: s.cfg.BaseURL.JoinPath("join", token).String(), ExpiresAt: expires, MaxUses: maxUses,
	}, nil
}

var errInviteInvalid = newProblem(http.StatusNotFound, "invite_invalid")

// GetInvite implements GET /invites/{token}.
func (s *Server) GetInvite(ctx context.Context, req api.GetInviteRequestObject) (api.GetInviteResponseObject, error) {
	if err := s.limitIP(ctx, ratelimit.InviteLookups); err != nil {
		return nil, err
	}
	row, err := s.store.GetValidInvite(ctx, db.GetValidInviteParams{TokenHash: s.tokens.Hash(req.Token), Now: s.now()})
	if store.IsNotFound(err) {
		return nil, errInviteInvalid
	} else if err != nil {
		return nil, err
	}
	return api.GetInvite200JSONResponse{HouseholdName: row.HouseholdName}, nil
}

// AcceptInvite implements POST /invites/{token}/accept.
func (s *Server) AcceptInvite(ctx context.Context, req api.AcceptInviteRequestObject) (api.AcceptInviteResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.limitIP(ctx, ratelimit.InviteAccepts); err != nil {
		return nil, err
	}
	var hid uuid.UUID
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		var err error
		hid, err = q.UseInvite(ctx, db.UseInviteParams{TokenHash: s.tokens.Hash(req.Token), Now: s.now()})
		if store.IsNotFound(err) {
			return errInviteInvalid
		} else if err != nil {
			return err
		}
		h, err := q.LockHousehold(ctx, hid)
		if err != nil {
			return err
		}
		loc, err := time.LoadLocation(h.Timezone)
		if err != nil {
			return err
		}
		today := schedule.DayOf(s.now(), loc).Time()
		alreadyMember := newProblem(http.StatusConflict, "already_member")
		_, err = q.GetActiveMembership(ctx, db.GetActiveMembershipParams{HouseholdID: hid, UserID: sess.user.ID, Today: today})
		if err == nil {
			return alreadyMember
		} else if !store.IsNotFound(err) {
			return err
		}
		_, err = q.CreateMembership(ctx, db.CreateMembershipParams{
			ID: store.NewID(), HouseholdID: hid, UserID: sess.user.ID, Role: "member", JoinedAt: today,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(hid, realtime.MemberChanged, hid)
	h, err := s.household(ctx, hid)
	return api.AcceptInvite201JSONResponse(h), err
}

// GetCharacter implements GET /households/{hid}/members/{mid}/character.
func (s *Server) GetCharacter(ctx context.Context, req api.GetCharacterRequestObject) (api.GetCharacterResponseObject, error) {
	if _, err := s.access(ctx, req.Hid); err != nil {
		return nil, err
	}
	raw, err := s.store.GetCharacter(ctx, db.GetCharacterParams{ID: req.Mid, HouseholdID: req.Hid})
	if store.IsNotFound(err) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	var c api.CharacterConfig
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	return api.GetCharacter200JSONResponse(c), nil
}

// PutCharacter implements PUT /households/{hid}/members/{mid}/character.
func (s *Server) PutCharacter(ctx context.Context, req api.PutCharacterRequestObject) (api.PutCharacterResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	if a.member.ID != req.Mid {
		return nil, errForbidden
	}
	c := *req.Body
	if err := validateCharacter(c); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	if err := s.store.UpsertCharacter(ctx, db.UpsertCharacterParams{ID: store.NewID(), MembershipID: req.Mid, Config: raw}); err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.CharacterChanged, req.Mid)
	return api.PutCharacter200JSONResponse(c), nil
}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// validateCharacter checks the shape only. Which sprites exist is up to the asset pack.
func validateCharacter(c api.CharacterConfig) error {
	if !c.Accessory.IsSpecified() {
		return invalid("accessory is required (may be null)")
	}
	indices := map[string]int{"skin": c.Skin, "hair.style": c.Hair.Style, "top": c.Top, "bottom": c.Bottom}
	if !c.Accessory.IsNull() {
		indices["accessory"] = c.Accessory.MustGet()
	}
	for field, v := range indices {
		if err := inRange(field, v, 0, 99); err != nil {
			return err
		}
	}
	if !hexColor.MatchString(c.Hair.Color) {
		return invalid("hair.color must look like #7a4b2a")
	}
	return nil
}

func loadTimezone(name string) (*time.Location, error) {
	loc, err := time.LoadLocation(name)
	if err != nil || name == "" || name == "Local" {
		return nil, invalid("unknown timezone")
	}
	return loc, nil
}
