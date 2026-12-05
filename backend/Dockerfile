FROM golang:alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /app

COPY go.mod ./
RUN go mod download || true

COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /scamshield-server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /scamshield-server /app/scamshield-server

EXPOSE 8080
ENTRYPOINT ["/app/scamshield-server"]
