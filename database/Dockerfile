# Image officielle MySQL 8 (léger avec Alpine si tu préfères : mysql:8-alpine)
FROM mysql:8

# --- Variables d'environnement par défaut ---
# ⚠️ Ces valeurs seront écrasées par celles de docker-compose.yml

# --- Optimisations ---
# 1. Volume pour la persistance des données
VOLUME /var/lib/mysql

# 2. Configuration des caractères (évite les erreurs d'encodage)
ENV MYSQL_INITDB_CHARSET=utf8mb4
ENV MYSQL_INITDB_COLLATION=utf8mb4_unicode_ci

# 3. (Optionnel) Copie des scripts SQL pour initialiser la DB
#    Place tes fichiers .sql dans ./docker-entrypoint-initdb.d/
#    Ils seront exécutés au 1er démarrage du conteneur.
# COPY ./init-sql/ /docker-entrypoint-initdb.d/

# --- Port par défaut ---
EXPOSE 3374

# --- Commande de démarrage (utilise le script d'entrée de MySQL) ---
CMD ["mysqld"]