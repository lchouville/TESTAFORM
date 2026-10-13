# ---- Étape 1 : Build de l'application React ----
FROM node:20-alpine AS builder

WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

# URL de l'API vue par le navigateur. Vide = même origine : nginx relaie
# /api vers le backend (voir nginx.conf).
ARG VITE_API_URL=""
ENV VITE_API_URL=$VITE_API_URL
RUN npm run build

# ---- Étape 2 : Serveur Nginx pour servir l'app ----
FROM nginx:alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /src/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
