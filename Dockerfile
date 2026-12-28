FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.24-alpine AS backend
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /app/backend/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -o /nota .

FROM alpine:3.21
RUN adduser -D -H -u 10001 nota
WORKDIR /app
COPY --from=backend /nota /usr/local/bin/nota
RUN mkdir -p /data && chown nota:nota /data
ENV ADDR=0.0.0.0:8080 DB_PATH=/data/nota.db
EXPOSE 8080
VOLUME ["/data"]
USER nota
ENTRYPOINT ["nota"]
