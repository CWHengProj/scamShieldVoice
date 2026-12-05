# Multi-stage Cloud Run Dockerfile (Angular 19 SPA + Go 1.23 Server)

# Stage 1: Build Angular frontend (includes cached /sample/*.wav clips)
FROM node:20-alpine AS frontend-builder
WORKDIR /frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build & test Go backend binary
FROM golang:alpine AS backend-builder
ENV GOTOOLCHAIN=auto
WORKDIR /backend
COPY backend/go.mod ./
RUN go mod download || true
COPY backend/ ./
RUN go mod tidy && go test ./... && CGO_ENABLED=0 GOOS=linux go build -o /scamshield-server ./cmd/server

# Stage 3: Minimal production runtime for Google Cloud Run
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=backend-builder /scamshield-server /app/scamshield-server
COPY --from=frontend-builder /frontend/dist/frontend/browser /app/web

ENV PORT=8080
ENV STATIC_DIR=/app/web
EXPOSE 8080

ENTRYPOINT ["/app/scamshield-server"]
