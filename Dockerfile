FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o room-booking ./cmd/server

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/room-booking /app/room-booking
COPY --from=builder /app/migrations /app/migrations

EXPOSE 8080

CMD ["/app/room-booking"]