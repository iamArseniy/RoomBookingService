package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"room-booking/internal/api"
	"room-booking/internal/domain"
	"room-booking/internal/usecase"

	"github.com/google/uuid"
)

type RoomHandler struct {
	usecase         usecase.RoomUsecase
	scheduleUsecase usecase.ScheduleUsecase
	slotUsecase     usecase.SlotUsecase
}

func NewRoom(uc usecase.RoomUsecase, scheduleUc usecase.ScheduleUsecase, slotUc usecase.SlotUsecase) *RoomHandler {
	return &RoomHandler{usecase: uc, scheduleUsecase: scheduleUc, slotUsecase: slotUc}
}

// POST /rooms/create (admin)
func (h *Handler) PostRoomsCreate(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, domain.UserRoleAdmin) {
		return
	}

	var body api.PostRoomsCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid request body")
		return
	}

	room, err := h.Room.usecase.Create(r.Context(), body.Name, body.Description, body.Capacity)
	if err != nil {
		writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"room": domainRoomToAPI(room)})
}

// GET /rooms/list (admin и user)
func (h *Handler) GetRoomsList(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.Room.usecase.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		return
	}

	result := make([]api.Room, len(rooms))
	for i, room := range rooms {
		result[i] = domainRoomToAPI(room)
	}
	writeJSON(w, http.StatusOK, map[string]any{"rooms": result})
}

// POST /rooms/{roomId}/schedule/create (admin)
func (h *Handler) PostRoomsRoomIdScheduleCreate(w http.ResponseWriter, r *http.Request, roomId api.RoomIdPath) {
	if !requireRole(w, r, domain.UserRoleAdmin) {
		return
	}

	var body api.PostRoomsRoomIdScheduleCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid request body")
		return
	}

	schedule, err := h.Room.scheduleUsecase.Create(
		r.Context(),
		roomId.String(),
		body.StartTime,
		body.EndTime,
		body.DaysOfWeek,
	)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidDaysOfWeek):
			writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, err.Error())
		case errors.Is(err, usecase.ErrRoomNotFound):
			writeError(w, http.StatusNotFound, api.ROOMNOTFOUND, err.Error())
		case errors.Is(err, usecase.ErrScheduleExists):
			writeError(w, http.StatusConflict, api.SCHEDULEEXISTS, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"schedule": domainScheduleToAPI(schedule)})
}

// GET /rooms/{roomId}/slots/list (admin и user)
func (h *Handler) GetRoomsRoomIdSlotsList(w http.ResponseWriter, r *http.Request, roomId api.RoomIdPath, params api.GetRoomsRoomIdSlotsListParams) {
	date := params.Date.Time

	slots, err := h.Room.slotUsecase.ListByRoomAndDate(r.Context(), roomId.String(), date)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrRoomNotFound):
			writeError(w, http.StatusNotFound, api.ROOMNOTFOUND, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		}
		return
	}

	result := make([]api.Slot, len(slots))
	for i, s := range slots {
		result[i] = domainSlotToAPI(s)
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": result})
}

func domainRoomToAPI(r *domain.Room) api.Room {
	room := api.Room{
		Id:        mustParseUUID(r.ID),
		Name:      r.Name,
		CreatedAt: &r.CreatedAt,
	}
	if r.Description != nil {
		room.Description = r.Description
	}
	if r.Capacity != nil {
		room.Capacity = r.Capacity
	}
	return room
}

func domainScheduleToAPI(s *domain.Schedule) api.Schedule {
	id := mustParseUUID(s.ID)
	roomId := mustParseUUID(s.RoomID)
	return api.Schedule{
		Id:         &id,
		RoomId:     roomId,
		DaysOfWeek: s.DaysOfWeek,
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
	}
}

func domainSlotToAPI(s *domain.Slot) api.Slot {
	return api.Slot{
		Id:     mustParseUUID(s.ID),
		RoomId: mustParseUUID(s.RoomID),
		Start:  s.StartTime,
		End:    s.EndTime,
	}
}

func mustParseUUID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}
