package main

import (
	"context"
	"log"
	"os"
	"room-booking/internal/infrastructure"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:qwerty007@localhost:5433/booking_db?sslmode=disable"
	}

	pool, err := infrastructure.NewPostgresPool(dbURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()

	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)

	adminID := uuid.New()
	userID := uuid.New()
	_, err = pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role) VALUES
		($1, 'admin@test.com', $3, 'admin'),
		($2, 'user@test.com',  $3, 'user')
		ON CONFLICT (email) DO NOTHING
	`, adminID, userID, string(hash))
	if err != nil {
		log.Fatalf("seed users: %v", err)
	}
	log.Println("users seeded (admin@test.com, user@test.com) password: secret123")

	rooms := []struct {
		name     string
		desc     string
		capacity int
	}{
		{"Room A", "Main conference room", 10},
		{"Room B", "Small meeting room", 4},
		{"Room C", "Board room", 20},
	}

	roomIDs := make([]uuid.UUID, len(rooms))
	for i, r := range rooms {
		roomIDs[i] = uuid.New()
		_, err = pool.Exec(ctx, `
			INSERT INTO rooms (id, name, description, capacity) VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
		`, roomIDs[i], r.name, r.desc, r.capacity)
		if err != nil {
			log.Fatalf("seed room %s: %v", r.name, err)
		}
	}
	log.Printf("%d rooms seeded", len(rooms))

	for _, roomID := range roomIDs {
		scheduleID := uuid.New()
		_, err = pool.Exec(ctx, `
			INSERT INTO schedules (id, room_id, start_time, end_time, days_of_week)
			VALUES ($1, $2, '09:00', '18:00', '{1,2,3,4,5}')
			ON CONFLICT (room_id) DO NOTHING
		`, scheduleID, roomID)
		if err != nil {
			log.Fatalf("seed schedule: %v", err)
		}

		for day := 1; day <= 7; day++ {
			date := time.Now().AddDate(0, 0, day)
			if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
				continue
			}
			for hour := 9; hour < 18; hour++ {
				for _, min := range []int{0, 30} {
					start := time.Date(date.Year(), date.Month(), date.Day(), hour, min, 0, 0, time.UTC)
					end := start.Add(30 * time.Minute)
					_, err = pool.Exec(ctx, `
							INSERT INTO slots (id, room_id, start_time, end_time)
							VALUES ($1, $2, $3, $4)
							ON CONFLICT (room_id, start_time) DO NOTHING
						`, uuid.New(), roomID, start, end)
					if err != nil {
						log.Fatalf("seed slot: %v", err)
					}
				}
			}
		}
	}
	log.Println("schedules and slots seeded")
	log.Println("Seed complete!")
}
