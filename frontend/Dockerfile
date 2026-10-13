# ---- Étape 1 : Build de l'application React ----
FROM node:20-alpine AS builder

# Définir le répertoire de travail
WORKDIR frontend

# Copier package.json et package-lock.json
COPY package*.json ./

# Installer les dépendances
RUN npm install

# Copier le reste du code source
COPY . .

# Builder l'application
RUN npm run build

# ---- Étape 2 : Serveur Nginx pour servir l'app ----
FROM nginx:alpine

# Copier la configuration Nginx personnalisée (optionnel)
# COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copier les fichiers build depuis l'étape précédente
COPY --from=builder TESTAFORM/builds /usr/share/nginx/html

# Exposer le port 80 (par défaut pour Nginx)
EXPOSE 80

# Démarrer Nginx
CMD ["nginx", "-g", "daemon off;"]