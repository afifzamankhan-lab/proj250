# stage 1: binary build
FROM golang:1.26-alpine AS builder

WORKDIR /app

# git ar ca-certificates install
RUN apk add --no-cache git ca-certificates

# go mod ar sum file copy
COPY go.mod go.sum ./
RUN go mod download

# source code ar migration copy
COPY . .

# static linked binary build
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/server ./cmd/server

# stage 2: choto final image
FROM alpine:3.19

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

# security r jonno root na emon user banai
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /app/bin/server /app/server
COPY --from=builder /app/migrations /app/migrations
COPY --from=builder /app/.env.example /app/.env

USER appuser

EXPOSE 8080

CMD ["/app/server"]
