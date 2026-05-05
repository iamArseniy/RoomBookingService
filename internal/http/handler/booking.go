package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"room-booking/internal/api"
	"room-booking/internal/domain"
	"room-booking/internal/http/middleware"
	"room-booking/internal/usecase"
)

type BookingHandler struct {
	usecase usecase.BookingUsecase
}

func NewBooking(uc usecase.BookingUsecase) *BookingHandler {
	return &BookingHandler{usecase: uc}
}

// POST /bookings/create (user)
func (h *Handler) PostBookingsCreate(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, domain.UserRoleUser) {
		return
	}

	var body api.PostBookingsCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid request body")
		return
	}

	userID, _ := middleware.GetUserID(r.Context())
	createLink := body.CreateConferenceLink != nil && *body.CreateConferenceLink

	booking, err := h.Booking.usecase.Create(r.Context(), userID, body.SlotId.String(), createLink)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrSlotNotFound):
			writeError(w, http.StatusNotFound, api.SLOTNOTFOUND, err.Error())
		case errors.Is(err, usecase.ErrSlotAlreadyBooked):
			writeError(w, http.StatusConflict, api.SLOTALREADYBOOKED, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"booking": domainBookingToAPI(booking)})
}

// GET /bookings/my (user)
func (h *Handler) GetBookingsMy(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, domain.UserRoleUser) {
		return
	}

	userID, _ := middleware.GetUserID(r.Context())

	bookings, err := h.Booking.usecase.ListMy(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		return
	}

	result := make([]api.Booking, len(bookings))
	for i, b := range bookings {
		result[i] = domainBookingToAPI(b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookings": result})
}

// GET /bookings/list (admin)
func (h *Handler) GetBookingsList(w http.ResponseWriter, r *http.Request, params api.GetBookingsListParams) {
	if !requireRole(w, r, domain.UserRoleAdmin) {
		return
	}

	page, pageSize := 1, 20
	if params.Page != nil && *params.Page > 0 {
		page = *params.Page
	}
	if params.PageSize != nil && *params.PageSize > 0 {
		pageSize = *params.PageSize
	}

	result, err := h.Booking.usecase.ListAll(r.Context(), page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		return
	}

	bookings := make([]api.Booking, len(result.Items))
	for i, b := range result.Items {
		bookings[i] = domainBookingToAPI(b)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"bookings": bookings,
		"pagination": api.Pagination{
			Page:     result.Page,
			PageSize: result.PageSize,
			Total:    result.Total,
		},
	})
}

// POST /bookings/{bookingId}/cancel
func (h *Handler) PostBookingsBookingIdCancel(w http.ResponseWriter, r *http.Request, bookingId api.BookingIdPath) {
	if !requireRole(w, r, domain.UserRoleUser) {
		return
	}

	userID, _ := middleware.GetUserID(r.Context())

	booking, err := h.Booking.usecase.Cancel(r.Context(), userID, bookingId.String())
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrBookingNotFound):
			writeError(w, http.StatusNotFound, api.BOOKINGNOTFOUND, err.Error())
		case errors.Is(err, usecase.ErrNotYourBooking):
			writeError(w, http.StatusForbidden, api.FORBIDDEN, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"booking": domainBookingToAPI(booking)})
}

func domainBookingToAPI(b *domain.Booking) api.Booking {
	booking := api.Booking{
		Id:        mustParseUUID(b.ID),
		SlotId:    mustParseUUID(b.SlotID),
		UserId:    mustParseUUID(b.UserID),
		Status:    api.BookingStatus(b.Status),
		CreatedAt: &b.CreatedAt,
	}
	if b.ConferenceLink != nil {
		booking.ConferenceLink = b.ConferenceLink
	}
	return booking
}
