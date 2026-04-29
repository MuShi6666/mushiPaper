FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod tidy && go build -o server ./cmd/server

FROM alpine:3.22

WORKDIR /app
COPY --from=builder /app/server /app/server
COPY .env.example /app/.env.example

EXPOSE 8080
CMD ["./server"]
