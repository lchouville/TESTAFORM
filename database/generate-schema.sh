#!/usr/bin/env bash
# Régénère schema.sql depuis le modèle de bibliotheque-donnees.html (onglet MPD).
# Le modèle (ENTITIES + ASSOCS) est la source unique : on le modifie dans le
# HTML, puis on relance ce script. Nécessite Node.
#
#   ./database/generate-schema.sh
set -euo pipefail

cd "$(dirname "$0")"

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

# Du modèle jusqu'au générateur SQL inclus, sans la partie rendu (DOM).
sed -n '/^var UUID = /,/^\/\* ---------- rendu/p' bibliotheque-donnees.html | sed '$d' > "$tmp"
echo 'process.stdout.write(fullDdl());' >> "$tmp"

node "$tmp" > schema.sql
echo "schema.sql régénéré ($(grep -c 'CREATE TABLE' schema.sql) tables)."
