import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // En dev, /api est relayé vers le backend local : le front et l'API
    // partagent la même origine, comme derrière nginx en Docker, et le
    // cookie de session circule sans CORS.
    proxy: {
      '/api': process.env.API_PROXY_TARGET || 'http://localhost:8081',
    },
  },
  build: {
    target: 'es2022',
    // les images sont déjà optimisées (WebP) : pas d'inlining base64 qui
    // alourdirait le JS sans pouvoir être mis en cache séparément
    assetsInlineLimit: 0,
  },
})
