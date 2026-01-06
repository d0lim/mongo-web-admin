# Build frontend
FROM node:20-alpine AS frontend
WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci
COPY frontend .
RUN npm run build

# Build backend
FROM golang:1.22-alpine AS backend
WORKDIR /app
RUN apk add --no-cache gcc musl-dev
COPY backend/go.* ./
RUN go mod download
COPY backend .
COPY --from=frontend /app/../backend/static ./static
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o mongo-admin .

# Final image
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend /app/mongo-admin .
RUN mkdir -p /app/data

EXPOSE 3000

ENV PORT=3000
ENV DATA_DIR=/app/data

CMD ["./mongo-admin"]
