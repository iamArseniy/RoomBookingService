package handler

import (
	"encoding/json"
	"net/http"

	"room-booking/internal/api"
	"room-booking/internal/usecase"
)

type Handler struct {
	Auth    *AuthHandler
	Booking *BookingHandler
	Room    *RoomHandler
}

type AuthHandler struct {
	usecase usecase.AuthUsecase
}

func NewAuth(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{usecase: uc}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code api.ErrorResponseErrorCode, msg string) {
	writeJSON(w, status, api.ErrorResponse{
		Error: struct {
			Code    api.ErrorResponseErrorCode `json:"code"`
			Message string                     `json:"message"`
		}{Code: code, Message: msg},
	})
}
