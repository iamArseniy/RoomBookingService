package handler

import (
	"net/http"
	"room-booking/internal/api"
	"room-booking/internal/domain"
	"room-booking/internal/http/middleware"
)

func requireRole(w http.ResponseWriter, r *http.Request, role domain.UserRole) bool {
	actual, ok := middleware.GetRole(r.Context())
	if !ok || actual != role {
		writeError(w, http.StatusForbidden, api.FORBIDDEN, "insufficient permissions")
		return false
	}
	return true
}
