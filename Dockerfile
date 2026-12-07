FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/recetas-api ./cmd/api

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 10001 appuser
WORKDIR /app
COPY --from=build --chown=appuser:appuser /out/recetas-api /usr/local/bin/recetas-api

USER appuser
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/recetas-api"]
