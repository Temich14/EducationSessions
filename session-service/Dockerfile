FROM golang:1.23-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/session-service ./cmd/session-service

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/session-service /app/session-service
COPY boot.yaml /app/boot.yaml
ENV TZ=UTC
EXPOSE 8080
ENTRYPOINT ["/app/session-service"]
