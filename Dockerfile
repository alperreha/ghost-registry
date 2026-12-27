FROM node:24-alpine AS frontend
WORKDIR /src
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal/ ./internal/
COPY cmd/server/ ./cmd/server/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ghost-server ./cmd/server

FROM alpine:3.23
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 ghost
WORKDIR /app
COPY --from=frontend /src/dist ./web/dist
COPY --from=backend /out/ghost-server /usr/local/bin/
USER ghost
ENV LISTEN_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["ghost-server"]
