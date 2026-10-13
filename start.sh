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

DB_VOLUME=testaform_db_data

# MySQL ne lit MYSQL_PASSWORD qu'à l'initialisation du volume : un nouveau
# .env face à une base déjà initialisée donne « Access denied ».
if [ ! -f .env ] && docker volume inspect "$DB_VOLUME" >/dev/null 2>&1; then
  cat >&2 <<MSG
Une base existe déjà (volume $DB_VOLUME) mais il n'y a pas de .env :
de nouveaux mots de passe ne correspondraient pas à ceux de cette base.

  - Repartir d'une base vide (données supprimées) :
      docker volume rm $DB_VOLUME && ./start.sh
  - Ou garder la base : cp .env.example .env, puis y mettre les mots de
    passe utilisés à sa création (DB_PASSWORD, DB_ROOT_PASSWORD).
MSG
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
    started=$(date +%s)
    docker compose up -d --build
    echo "Attente de l'API (la base s'initialise au premier lancement)..."
    for _ in $(seq 1 60); do
      # /api/me répond 401 quand le backend tourne ; nginx renvoie 502 sinon
      code=$(curl -s -o /dev/null -w '%{http_code}' "http://localhost:${FRONT_PORT:-8080}/api/me" || true)
      if [ "$code" = "401" ] || [ "$code" = "200" ]; then
        echo
        echo "TESTAFORM est lancé :"
        echo "  Frontend : http://localhost:${FRONT_PORT:-8080}"
        echo "  API      : http://localhost:${BACK_PORT:-8081}"
        echo "  MySQL    : localhost:${DB_HOST_PORT:-3374}"
        echo "  Admin    : ${ADMIN_EMAIL:-} (mot de passe : ADMIN_PASSWORD dans .env)"
        exit 0
      fi
      if docker compose logs --since "$started" backend 2>/dev/null | grep -q "Access denied"; then
        cat >&2 <<MSG

La base refuse les identifiants du .env : elle a été initialisée avec
d'autres mots de passe (MySQL ne les lit qu'à la création du volume).
  - Repartir d'une base vide (données supprimées) : ./start.sh reset && ./start.sh
  - Ou remettre dans .env les mots de passe d'origine de la base.
MSG
        exit 1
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
