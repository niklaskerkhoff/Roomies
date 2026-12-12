package httpapi

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"roomies/internal/http/api"
	"roomies/internal/realtime"
	"roomies/internal/schedule"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// ListAbsences implements GET /households/{hid}/absences.
func (s *Server) ListAbsences(ctx context.Context, req api.ListAbsencesRequestObject) (api.ListAbsencesResponseObject, error) {
	if _, err := s.access(ctx, req.Hid); err != nil {
		return nil, err
	}
	rows, err := s.store.ListAbsences(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	res := make(api.ListAbsences200JSONResponse, len(rows))
	for i, a := range rows {
		res[i] = toAbsence(a)
	}
	return res, nil
}

// CreateAbsence implements POST /households/{hid}/absences.
func (s *Server) CreateAbsence(ctx context.Context, req api.CreateAbsenceRequestObject) (api.CreateAbsenceResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	memberID := or(req.Body.MemberId, a.member.ID)
	if err := s.requireOwnOrAdmin(ctx, a, memberID); err != nil {
		return nil, err
	}
	row := db.Absence{StartDate: req.Body.StartDate.Time, EndDate: timePtr(patchNull(nil, req.Body.EndDate)), Note: or(req.Body.Note, "")}
	if row, err = cleanAbsence(row); err != nil {
		return nil, err
	}
	row, err = s.store.CreateAbsence(ctx, db.CreateAbsenceParams{
		ID: store.NewID(), MembershipID: memberID, StartDate: row.StartDate, EndDate: row.EndDate, Note: row.Note,
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.AbsenceChanged, row.ID)
	return api.CreateAbsence201JSONResponse(toAbsence(row)), nil
}

// UpdateAbsence implements PATCH /households/{hid}/absences/{aid}.
func (s *Server) UpdateAbsence(ctx context.Context, req api.UpdateAbsenceRequestObject) (api.UpdateAbsenceResponseObject, error) {
	row, err := s.editableAbsence(ctx, req.Hid, req.Aid)
	if err != nil {
		return nil, err
	}
	if req.Body.StartDate != nil {
		row.StartDate = req.Body.StartDate.Time
	}
	row.EndDate = timePtr(patchNull(datePtr(row.EndDate), req.Body.EndDate))
	row.Note = or(req.Body.Note, row.Note)
	if row, err = cleanAbsence(row); err != nil {
		return nil, err
	}
	row, err = s.store.UpdateAbsence(ctx, db.UpdateAbsenceParams{ID: row.ID, StartDate: row.StartDate, EndDate: row.EndDate, Note: row.Note})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.AbsenceChanged, row.ID)
	return api.UpdateAbsence200JSONResponse(toAbsence(row)), nil
}

// DeleteAbsence implements DELETE /households/{hid}/absences/{aid}.
func (s *Server) DeleteAbsence(ctx context.Context, req api.DeleteAbsenceRequestObject) (api.DeleteAbsenceResponseObject, error) {
	row, err := s.editableAbsence(ctx, req.Hid, req.Aid)
	if err != nil {
		return nil, err
	}
	if err := s.store.DeleteAbsence(ctx, row.ID); err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.AbsenceChanged, row.ID)
	return api.DeleteAbsence204Response{}, nil
}

// editableAbsence loads an absence that the current user may change.
func (s *Server) editableAbsence(ctx context.Context, hid, aid uuid.UUID) (db.Absence, error) {
	a, err := s.access(ctx, hid)
	if err != nil {
		return db.Absence{}, err
	}
	row, err := s.store.GetAbsence(ctx, db.GetAbsenceParams{ID: aid, HouseholdID: hid})
	if store.IsNotFound(err) {
		return db.Absence{}, errNotFound
	} else if err != nil {
		return db.Absence{}, err
	}
	return row, s.requireOwnOrAdmin(ctx, a, row.MembershipID)
}

// requireOwnOrAdmin allows members to act for themselves and admins to act for everybody
// in their household.
func (s *Server) requireOwnOrAdmin(ctx context.Context, a access, memberID uuid.UUID) error {
	if memberID == a.member.ID {
		return nil
	}
	if !a.admin() {
		return errForbidden
	}
	_, err := s.store.GetMembership(ctx, db.GetMembershipParams{ID: memberID, HouseholdID: a.household.ID})
	if store.IsNotFound(err) {
		return invalid("unknown member")
	}
	return err
}

func cleanAbsence(a db.Absence) (db.Absence, error) {
	if a.EndDate != nil && !a.EndDate.After(a.StartDate) {
		return a, invalid("endDate must be after startDate")
	}
	// Guards the day-by-day calculations against typos such as the year 0226.
	if a.StartDate.Year() < 2000 || a.StartDate.Year() > 2100 {
		return a, invalid("startDate is out of range")
	}
	a.Note = strings.TrimSpace(a.Note)
	if utf8.RuneCountInString(a.Note) > 200 {
		return a, invalid("note must have at most 200 characters")
	}
	return a, nil
}

// currentAbsence picks the absence covering today that ends last.
func currentAbsence(absences []db.Absence, memberID uuid.UUID, today schedule.Day) *api.Absence {
	day := today.Time()
	var current *db.Absence
	for i, a := range absences {
		if a.MembershipID != memberID || a.StartDate.After(day) || (a.EndDate != nil && !a.EndDate.After(day)) {
			continue
		}
		if current == nil || endsLater(a.EndDate, current.EndDate) {
			current = &absences[i]
		}
	}
	if current == nil {
		return nil
	}
	res := toAbsence(*current)
	return &res
}

// endsLater compares end dates where nil means never.
func endsLater(a, b *time.Time) bool {
	return b != nil && (a == nil || a.After(*b))
}

func toAbsence(a db.Absence) api.Absence {
	return api.Absence{
		Id: a.ID, MemberId: a.MembershipID, StartDate: date(a.StartDate), EndDate: null(datePtr(a.EndDate)), Note: a.Note,
	}
}
