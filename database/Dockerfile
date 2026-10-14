# Image officielle MySQL 8 (schema.sql demande MySQL 8.0.13+ ou MariaDB 10.5+)
FROM mysql:8

# Encodage par défaut (évite les erreurs d'accents)
ENV MYSQL_INITDB_CHARSET=utf8mb4
ENV MYSQL_INITDB_COLLATION=utf8mb4_unicode_ci

# Scripts exécutés au 1er démarrage (volume vide) uniquement, par ordre alphabétique
COPY schema.sql /docker-entrypoint-initdb.d/01-schema.sql
COPY seed.sql   /docker-entrypoint-initdb.d/02-seed.sql
# Données fictives pour le développement : à retirer avant tout déploiement réel
COPY demo.sql   /docker-entrypoint-initdb.d/03-demo.sql

EXPOSE 3306

CMD ["mysqld", "--character-set-server=utf8mb4", "--collation-server=utf8mb4_unicode_ci"]
