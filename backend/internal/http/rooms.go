package httpapi

import (
	"context"

	"github.com/google/uuid"

	"roomies/internal/http/api"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// ListRooms implements GET /households/{hid}/rooms.
func (s *Server) ListRooms(ctx context.Context, req api.ListRoomsRequestObject) (api.ListRoomsResponseObject, error) {
	if _, err := s.access(ctx, req.Hid); err != nil {
		return nil, err
	}
	rooms, err := s.rooms(ctx, req.Hid)
	return api.ListRooms200JSONResponse(rooms), err
}

// CreateRoom implements POST /households/{hid}/rooms.
func (s *Server) CreateRoom(ctx context.Context, req api.CreateRoomRequestObject) (api.CreateRoomResponseObject, error) {
	if _, err := s.adminAccess(ctx, req.Hid); err != nil {
		return nil, err
	}
	name, err := cleanText("name", req.Body.Name, 40)
	if err != nil {
		return nil, err
	}
	if !req.Body.Template.Valid() {
		return nil, invalid("unknown room template")
	}
	room, err := s.store.CreateRoom(ctx, db.CreateRoomParams{
		ID: store.NewID(), HouseholdID: req.Hid, Name: name, Template: string(req.Body.Template),
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.HouseholdChanged, room.ID)
	return api.CreateRoom201JSONResponse(toRoom(room)), nil
}

// UpdateRoom implements PATCH /households/{hid}/rooms/{rid}.
func (s *Server) UpdateRoom(ctx context.Context, req api.UpdateRoomRequestObject) (api.UpdateRoomResponseObject, error) {
	if _, err := s.adminAccess(ctx, req.Hid); err != nil {
		return nil, err
	}
	room, err := s.store.GetRoom(ctx, db.GetRoomParams{ID: req.Rid, HouseholdID: req.Hid})
	if store.IsNotFound(err) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	name, err := cleanText("name", or(req.Body.Name, room.Name), 40)
	if err != nil {
		return nil, err
	}
	template := or(req.Body.Template, api.RoomTemplate(room.Template))
	if !template.Valid() {
		return nil, invalid("unknown room template")
	}
	order := or(req.Body.SortOrder, int(room.SortOrder))
	if err := inRange("sortOrder", order, 0, 10_000); err != nil {
		return nil, err
	}
	room, err = s.store.UpdateRoom(ctx, db.UpdateRoomParams{ID: room.ID, Name: name, Template: string(template), SortOrder: int32(order)})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.HouseholdChanged, room.ID)
	return api.UpdateRoom200JSONResponse(toRoom(room)), nil
}

// DeleteRoom implements DELETE /households/{hid}/rooms/{rid}.
func (s *Server) DeleteRoom(ctx context.Context, req api.DeleteRoomRequestObject) (api.DeleteRoomResponseObject, error) {
	if _, err := s.adminAccess(ctx, req.Hid); err != nil {
		return nil, err
	}
	n, err := s.store.DeleteRoom(ctx, db.DeleteRoomParams{ID: req.Rid, HouseholdID: req.Hid})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNotFound
	}
	s.hub.Publish(req.Hid, realtime.HouseholdChanged, req.Rid)
	return api.DeleteRoom204Response{}, nil
}

func (s *Server) rooms(ctx context.Context, hid uuid.UUID) ([]api.Room, error) {
	rows, err := s.store.ListRooms(ctx, hid)
	if err != nil {
		return nil, err
	}
	rooms := make([]api.Room, len(rows))
	for i, r := range rows {
		rooms[i] = toRoom(r)
	}
	return rooms, nil
}

func toRoom(r db.Room) api.Room {
	return api.Room{Id: r.ID, Name: r.Name, Template: api.RoomTemplate(r.Template), SortOrder: int(r.SortOrder)}
}
