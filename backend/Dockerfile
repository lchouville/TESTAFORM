# ---- Étape 1 : Build de l'application Go ----
FROM golang:1.22-alpine AS builder

WORKDIR /src

# Dépendances d'abord (go.sum est versionné) pour profiter du cache Docker
COPY go.mod go.sum ./
RUN go mod download

# Code source puis compilation du seul binaire serveur
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

# ---- Étape 2 : Image finale légère ----
FROM alpine:3.20

RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /out/server /app/server

# Port par défaut du serveur (APP_PORT)
EXPOSE 8081

CMD ["/app/server"]
