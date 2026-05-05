package main

import (
	"log"
	"net/http"
	"time"

	"room-booking/internal/config"
	apphttp "room-booking/internal/http"
	"room-booking/internal/infrastructure"
	"room-booking/internal/usecase"
)

func main() {
	cfg := config.Load()

	pool, err := infrastructure.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	userRepo := infrastructure.NewUserRepository(pool)
	bookingRepo := infrastructure.NewBookingRepository(pool)
	slotRepo := infrastructure.NewSlotRepository(pool)
	roomRepo := infrastructure.NewRoomRepository(pool)
	scheduleRepo := infrastructure.NewScheduleRepository(pool)
	txManager := infrastructure.NewTxManager(pool)

	authUsecase := usecase.NewAuthUsecase(userRepo, cfg.JWTSecret, cfg.JWTduration)
	bookingUsecase := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	roomUsecase := usecase.NewRoomUsecase(roomRepo)
	scheduleUsecase := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	slotUsecase := usecase.NewSlotUsecase(slotRepo, roomRepo)
	
	router := apphttp.New(
		authUsecase,
		bookingUsecase,
		roomUsecase,
		scheduleUsecase,
		slotUsecase,
	)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	log.Printf("Starting server on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}
