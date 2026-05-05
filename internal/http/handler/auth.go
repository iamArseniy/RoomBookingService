package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"room-booking/internal/domain"
	"room-booking/internal/usecase"

	"room-booking/internal/api"

	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
)

// POST /login
func (h *Handler) PostLogin(w http.ResponseWriter, r *http.Request) {
	var body api.PostLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid request body")
		return
	}

	token, err := h.Auth.usecase.Login(r.Context(), string(body.Email), body.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, api.UNAUTHORIZED, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, api.Token{Token: token})
}

// POST /register
func (h *Handler) PostRegister(w http.ResponseWriter, r *http.Request) {
	var body api.PostRegisterJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid request body")
		return
	}

	user, err := h.Auth.usecase.Register(
		r.Context(),
		string(body.Email),
		body.Password,
		domain.UserRole(body.Role),
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, api.User{
		Id:        uuid.MustParse(user.ID),
		Email:     types.Email(user.Email),
		Role:      api.UserRole(user.Role),
		CreatedAt: &user.CreatedAt,
	})
}

// POST /dummyLogin
func (h *Handler) PostDummyLogin(w http.ResponseWriter, r *http.Request) {
	var body api.PostDummyLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid request body")
		return
	}

	token, err := h.Auth.usecase.DummyLogin(r.Context(), domain.UserRole(body.Role))
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			writeError(w, http.StatusBadRequest, api.INVALIDREQUEST, "invalid role")
			return
		}
		writeError(w, http.StatusInternalServerError, api.INTERNALERROR, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, api.Token{Token: token})
}
