// Faux backend du build « démo » (VITE_DEMO) : sert des réponses figées de
// l'API réelle (voir scripts/snapshot-demo.mjs). Aucune donnée n'est jamais
// envoyée ni enregistrée : tout appel d'écriture est refusé.
import { ApiError } from '../api/client'
import fixtures from './fixtures.json'

export const DEMO_ROLES = ['league_admin', 'delegate_user', 'accountant_reader']
const SESSION_KEY = 'demo-session'
const ROLE_KEY = 'demo-role'

export const demoRole = () => sessionStorage.getItem(ROLE_KEY) ?? DEMO_ROLES[0]

export async function demoFetch(path, { method = 'GET', body } = {}) {
  if (method === 'POST' && path === '/api/login') {
    // Identifiants publics de la démo, affichés sur la page de connexion.
    if (body?.email?.trim() !== 'test' || body?.password !== 'test') throw new ApiError('Identifiants invalides', 401)
    sessionStorage.setItem(SESSION_KEY, '1')
    return fixtures.users[demoRole()].me
  }
  if (method === 'POST' && path === '/api/logout') {
    sessionStorage.removeItem(SESSION_KEY)
    return null
  }
  if (method !== 'GET') throw new ApiError('Mode démonstration : lecture seule, rien n’est enregistré.', 403)

  if (path in fixtures.public) return fixtures.public[path]
  if (!sessionStorage.getItem(SESSION_KEY)) throw new ApiError('Non connecté', 401)
  const data = fixtures.users[demoRole()].data
  if (path === '/api/me') return fixtures.users[demoRole()].me
  if (path in data) return data[path]
  throw new ApiError('Accès refusé ou indisponible dans la démonstration', 403)
}
