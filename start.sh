#!/usr/bin/env bash
# Lancement de TESTAFORM (base MySQL + backend Go + frontend React/nginx).
#
#   ./start.sh          construit les images et démarre tout
#   ./start.sh stop     arrête les conteneurs (données conservées)
#   ./start.sh logs     suit les logs
#   ./start.sh reset    arrête et SUPPRIME les données de la base
set -euo pipefail

cd "$(dirname "$0")"

if ! docker info >/dev/null 2>&1; then
  echo "Docker n'est pas joignable. Démarre Docker Desktop, ou ajoute ton utilisateur" >&2
  echo "au groupe docker (sudo usermod -aG docker \$USER puis reconnexion)." >&2
  exit 1
fi

# Premier lancement : .env à partir du modèle, avec des mots de passe aléatoires
if [ ! -f .env ]; then
  cp .env.example .env
  gen() { head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 24; }
  sed -i "s/^DB_ROOT_PASSWORD=.*/DB_ROOT_PASSWORD=$(gen)/; s/^DB_PASSWORD=.*/DB_PASSWORD=$(gen)/; s/^ADMIN_PASSWORD=.*/ADMIN_PASSWORD=$(gen)/" .env
  echo ".env créé avec des mots de passe générés."
fi

# shellcheck disable=SC1091
set -a; . ./.env; set +a

case "${1:-up}" in
  up)
    docker compose up -d --build
    echo "Attente de l'API (la base s'initialise au premier lancement)..."
    for _ in $(seq 1 60); do
      if [ "$(docker inspect -f '{{.State.Running}}' testaform_backend 2>/dev/null)" = "true" ] &&
         curl -s -o /dev/null "http://localhost:${FRONT_PORT:-8080}/api/login"; then
        echo
        echo "TESTAFORM est lancé :"
        echo "  Frontend : http://localhost:${FRONT_PORT:-8080}"
        echo "  API      : http://localhost:${BACK_PORT:-8081}"
        echo "  MySQL    : localhost:${DB_HOST_PORT:-3374}"
        echo "  Admin    : ${ADMIN_EMAIL:-} (mot de passe : ADMIN_PASSWORD dans .env)"
        exit 0
      fi
      sleep 2
    done
    echo "L'application ne répond pas après 2 min. Logs : ./start.sh logs" >&2
    docker compose ps >&2
    exit 1
    ;;
  stop)  docker compose down ;;
  logs)  docker compose logs -f ;;
  reset) docker compose down -v ;;
  *)     echo "Usage : $0 [up|stop|logs|reset]" >&2; exit 1 ;;
esac
