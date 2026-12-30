# Stage 1: Build Go application
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o gobank .

# Stage 2: Runtime container
FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/gobank .

EXPOSE 8080

CMD ["./gobank"]
