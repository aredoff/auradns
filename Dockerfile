FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY internal ./internal
COPY cmd ./cmd
COPY frontend/dist ./internal/web/static
RUN CGO_ENABLED=1 GOOS=linux go build -o /panel ./cmd/panel

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /panel /app/panel
EXPOSE 8080
ENTRYPOINT ["/app/panel"]
