# ---- Étape 1 : Build de l'application Go ----
FROM golang:1.22-alpine AS builder

# Définir le répertoire de travail
WORKDIR /app

# Copier les fichiers de dépendances
COPY go.mod go.sum ./

# Télécharger les dépendances
RUN go mod download

# Copier le code source
COPY . .

# Builder l'application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/backend ./...

# ---- Étape 2 : Image finale légère ----
FROM alpine:3.20

# Installer les dépendances nécessaires (ex: ca-certificates pour HTTPS)
RUN apk --no-cache add ca-certificates

# Copier le binaire depuis l'étape de build
COPY --from=builder /app/backend /app/backend

# Copier les fichiers de configuration (si nécessaire)
# COPY config.yml /app/config.yml

# Définir le répertoire de travail
WORKDIR /app

# Exposer le port (ex: 8080)
EXPOSE 8080

# Commande de démarrage
CMD ["/app/backend"]