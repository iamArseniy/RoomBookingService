package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	apphttp "room-booking/internal/http"
	"room-booking/internal/infrastructure"
	"room-booking/internal/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestServer(t *testing.T) (*httptest.Server, func()) {
	ctx := context.Background()

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:16-alpine"),
		postgres.WithDatabase("booking_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := infrastructure.NewPostgresPool(connStr)
	require.NoError(t, err)

	applyMigrations(t, pool)

	userRepo := infrastructure.NewUserRepository(pool)
	bookingRepo := infrastructure.NewBookingRepository(pool)
	slotRepo := infrastructure.NewSlotRepository(pool)
	roomRepo := infrastructure.NewRoomRepository(pool)
	scheduleRepo := infrastructure.NewScheduleRepository(pool)
	txManager := infrastructure.NewTxManager(pool)

	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", 24*time.Hour)
	bookingUsecase := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	roomUsecase := usecase.NewRoomUsecase(roomRepo)
	scheduleUsecase := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	slotUsecase := usecase.NewSlotUsecase(slotRepo, roomRepo)

	router := apphttp.New(authUsecase, bookingUsecase, roomUsecase, scheduleUsecase, slotUsecase)
	server := httptest.NewServer(router)

	cleanup := func() {
		server.Close()
		pool.Close()
		pgContainer.Terminate(ctx)
	}

	return server, cleanup
}

func applyMigrations(t *testing.T, pool *pgxpool.Pool) {
	sql, err := os.ReadFile("../../migrations/0001_initial.up.sql")
	require.NoError(t, err)
	_, err = pool.Exec(context.Background(), string(sql))
	require.NoError(t, err)
}

func doRequest(t *testing.T, server *httptest.Server, method, path string, body any, token string) *http.Response {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, err := http.NewRequest(method, server.URL+path, &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func dummyLogin(t *testing.T, server *httptest.Server, role string) string {
	resp := doRequest(t, server, "POST", "/dummyLogin", map[string]string{"role": role}, "")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	return result["token"]
}

// E2E: создание комнаты , расписания, брони
func TestE2E_CreateBooking(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	adminTok := dummyLogin(t, server, "admin")
	userTok := dummyLogin(t, server, "user")

	// 1. Создать комнату
	resp := doRequest(t, server, "POST", "/rooms/create", map[string]any{
		"name": "Room A", "capacity": 10,
	}, adminTok)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var roomResult map[string]any
	json.NewDecoder(resp.Body).Decode(&roomResult)
	roomID := roomResult["room"].(map[string]any)["id"].(string)

	// 2. Создать расписание
	resp2 := doRequest(t, server, "POST", fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]any{
		"startTime": "09:00", "endTime": "18:00", "daysOfWeek": []int{1, 2, 3, 4, 5},
	}, adminTok)
	defer resp2.Body.Close()
	require.Equal(t, http.StatusCreated, resp2.StatusCode)

	// 3. Получить слоты на завтра
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	resp3 := doRequest(t, server, "GET", fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow), nil, userTok)
	defer resp3.Body.Close()
	require.Equal(t, http.StatusOK, resp3.StatusCode)
	var slotsResult map[string]any
	json.NewDecoder(resp3.Body).Decode(&slotsResult)
	slots := slotsResult["slots"].([]any)
	require.NotEmpty(t, slots)
	slotID := slots[0].(map[string]any)["id"].(string)

	// 4. Создать бронь
	resp4 := doRequest(t, server, "POST", "/bookings/create", map[string]any{
		"slotId": slotID, "createConferenceLink": false,
	}, userTok)
	defer resp4.Body.Close()
	assert.Equal(t, http.StatusCreated, resp4.StatusCode)
}

// E2E: отмена брони
func TestE2E_CancelBooking(t *testing.T) {
	server, cleanup := setupTestServer(t)
	defer cleanup()

	adminTok := dummyLogin(t, server, "admin")
	userTok := dummyLogin(t, server, "user")

	// 1. Комната
	resp := doRequest(t, server, "POST", "/rooms/create", map[string]any{
		"name": "Room B", "capacity": 5,
	}, adminTok)
	var roomResult map[string]any
	json.NewDecoder(resp.Body).Decode(&roomResult)
	resp.Body.Close()
	roomID := roomResult["room"].(map[string]any)["id"].(string)

	// 2. Расписание
	resp2 := doRequest(t, server, "POST", fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]any{
		"startTime": "09:00", "endTime": "18:00", "daysOfWeek": []int{1, 2, 3, 4, 5},
	}, adminTok)
	resp2.Body.Close()

	// 3. Слоты
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	resp3 := doRequest(t, server, "GET", fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow), nil, userTok)
	var slotsResult map[string]any
	json.NewDecoder(resp3.Body).Decode(&slotsResult)
	resp3.Body.Close()
	slots := slotsResult["slots"].([]any)
	require.NotEmpty(t, slots)
	slotID := slots[0].(map[string]any)["id"].(string)

	// 4. Бронь
	resp4 := doRequest(t, server, "POST", "/bookings/create", map[string]any{
		"slotId": slotID,
	}, userTok)
	var bookingResult map[string]any
	json.NewDecoder(resp4.Body).Decode(&bookingResult)
	resp4.Body.Close()
	bookingID := bookingResult["booking"].(map[string]any)["id"].(string)

	// 5. Отмена
	resp5 := doRequest(t, server, "POST", fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userTok)
	defer resp5.Body.Close()
	assert.Equal(t, http.StatusOK, resp5.StatusCode)
}
