FROM node:22-alpine AS frontend
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/web/dist ./web/dist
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
