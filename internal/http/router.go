package http

import (
	"encoding/json"
	"net/http"
	"room-booking/internal/api"
	"room-booking/internal/http/handler"
	"room-booking/internal/http/middleware"
	"room-booking/internal/usecase"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func New(
	authUsecase usecase.AuthUsecase,
	bookingUsecase usecase.BookingUsecase,
	roomUsecase usecase.RoomUsecase,
	scheduleUsecase usecase.ScheduleUsecase,
	slotUsecase usecase.SlotUsecase,
) *chi.Mux {
	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	authHandler := handler.NewAuth(authUsecase)
	bookingHandler := handler.NewBooking(bookingUsecase)
	roomHandler := handler.NewRoom(roomUsecase, scheduleUsecase, slotUsecase)

	h := &handler.Handler{
		Auth:    authHandler,
		Booking: bookingHandler,
		Room:    roomHandler,
	}

	authMW := middleware.Auth(authUsecase)

	publicPaths := map[string]bool{
		"/dummyLogin": true,
		"/login":      true,
		"/register":   true,
	}

	r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	api.HandlerWithOptions(h, api.ChiServerOptions{
		BaseRouter: r,
		Middlewares: []api.MiddlewareFunc{
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if publicPaths[r.URL.Path] {
						next.ServeHTTP(w, r)
						return
					}
					authMW(next).ServeHTTP(w, r)
				})
			},
		},
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    "INVALID_REQUEST",
					"message": err.Error(),
				},
			})
		},
	})

	return r
}
