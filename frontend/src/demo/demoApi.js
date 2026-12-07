// Faux backend du build « démo » (VITE_DEMO) : sert des réponses figées de
// l'API réelle (voir scripts/snapshot-demo.mjs). Rien n'est jamais envoyé : la
// seule écriture permise, la saisie d'un résultat, reste dans le navigateur
// (localStorage) par-dessus ces réponses ; tout autre écriture est refusée.
import { ApiError } from '../api/client'
import fixtures from './fixtures.json'

export const DEMO_ROLES = ['league_admin', 'delegate_user', 'accountant_reader']
const SESSION_KEY = 'demo-session'
const ROLE_KEY = 'demo-role'

const RESULTS_KEY = 'demo-results' // { 'session|participant|test': performance }
export const resetDemoData = () => localStorage.removeItem(RESULTS_KEY)
const savedResults = () => JSON.parse(localStorage.getItem(RESULTS_KEY) ?? '{}')

// Niveau le plus haut dont le seuil est atteint (barème du test figé dans les fixtures).
function levelFor(data, testId, sex, band, performance) {
  const best = (data[`/api/tests/${testId}`]?.grids ?? [])
    .filter((g) => g.sex === sex && g.age_band === band && (g.comparator === '>=' ? performance >= g.threshold : performance <= g.threshold))
    .sort((a, b) => b.level_order - a.level_order)[0]
  return best ? { label: best.level, badge: best.level_badge, order: best.level_order } : null
}

// Fiche de saisie : les fixtures plus les résultats saisis dans ce navigateur.
function withSavedResults(sheet, data) {
  const saved = savedResults()
  const own = ([k]) => k.startsWith(`${sheet.session.id}|`)
  const edited = new Set(Object.entries(saved).filter(own).map(([k]) => k.split('|').slice(1).join('|')))
  const sex = (pid) => data[`/api/participants/${pid}`]?.sex
  const results = sheet.results.filter((r) => !edited.has(`${r.participant_id}|${r.test_id}`))
  for (const [k, performance] of Object.entries(saved).filter(own)) {
    const [, participant_id, test_id] = k.split('|')
    const band = sheet.participants.find((p) => p.id === participant_id)?.age_band
    results.push({ participant_id, test_id, performance, level: levelFor(data, test_id, sex(participant_id), band, performance) })
  }
  return { ...sheet, results }
}

function saveDemoResult(data, sessionId, { participant_id, test_id, performance }) {
  const sheet = data[`/api/sessions/${sessionId}/entry`]
  if (!sheet) throw new ApiError('Session introuvable', 404)
  if (sheet.session.status === 'closed') throw new ApiError('Cette session est terminée : elle n’est plus modifiable', 409)
  const person = sheet.participants.find((p) => p.id === participant_id)
  if (!person) throw new ApiError('Ce participant n’appartient pas à la session', 400)
  if (!sheet.tests.some((t) => t.id === test_id)) throw new ApiError('Ce test n’est pas proposé dans la session', 400)
  const saved = savedResults()
  const key = `${sessionId}|${participant_id}|${test_id}`
  if (performance === null) delete saved[key]
  else saved[key] = performance
  localStorage.setItem(RESULTS_KEY, JSON.stringify(saved))
  const level = performance === null ? null : levelFor(data, test_id, data[`/api/participants/${participant_id}`]?.sex, person.age_band, performance)
  return performance === null ? { participant_id, test_id } : { participant_id, test_id, performance, level }
}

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
  const entering = method === 'PUT' && path.match(/^\/api\/sessions\/([^/]+)\/results$/)
  if (entering) {
    if (!sessionStorage.getItem(SESSION_KEY)) throw new ApiError('Non connecté', 401)
    // Coupure réseau simulée depuis le bandeau : même échec qu'une connexion perdue.
    if (sessionStorage.getItem('demo-offline')) throw new TypeError('Failed to fetch')
    if (demoRole() === 'accountant_reader') throw new ApiError('Accès refusé', 403)
    return saveDemoResult(fixtures.users[demoRole()].data, entering[1], body)
  }
  if (method !== 'GET') throw new ApiError('Mode démonstration : seule la saisie de résultats est possible, rien n’est envoyé.', 403)

  if (path in fixtures.public) return fixtures.public[path]
  if (!sessionStorage.getItem(SESSION_KEY)) throw new ApiError('Non connecté', 401)
  const data = fixtures.users[demoRole()].data
  if (path === '/api/me') return fixtures.users[demoRole()].me
  if (path in data) return /^\/api\/sessions\/[^/]+\/entry$/.test(path) ? withSavedResults(data[path], data) : data[path]
  throw new ApiError('Accès refusé ou indisponible dans la démonstration', 403)
}
