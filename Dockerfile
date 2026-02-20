FROM golang:1.24-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/parrot-help-desk ./cmd/main.go

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/parrot-help-desk /app/parrot-help-desk
COPY migrations /app/migrations
COPY internal/config /app/internal/config

EXPOSE 8080

CMD ["/app/parrot-help-desk"]
