// Fige les réponses GET de l'API réelle (données de démo fictives de
// database/demo.sql) dans src/demo/fixtures.json, pour le build « démo »
// sans backend. Usage : BASE=http://localhost:8080 node scripts/snapshot-demo.mjs
import { writeFileSync } from 'node:fs'

const BASE = process.env.BASE ?? 'http://localhost:8080'
const PASSWORD = process.env.DEMO_PASSWORD ?? 'Main2026' // mot de passe des comptes de démo (demo.sql)
const USERS = {
  league_admin: 'marc.lefebvre@ligue.example',
  delegate_user: 'sophie.martin@acrouen.example',
  accountant_reader: 'claire.petit@ligue.example',
}
const PUBLIC_TOKEN = 'demo-participant-token'

async function session(email) {
  const res = await fetch(`${BASE}/api/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password: PASSWORD }),
  })
  if (!res.ok) throw new Error(`login ${email}: ${res.status}`)
  const cookie = res.headers.getSetCookie().map((c) => c.split(';')[0]).join('; ')
  return async (path) => {
    const r = await fetch(`${BASE}${path}`, { headers: { Cookie: cookie, 'Content-Type': 'application/json' } })
    return r.ok ? r.json() : undefined
  }
}

const out = { users: {}, public: {} }
for (const [role, email] of Object.entries(USERS)) {
  const get = await session(email)
  const data = {}
  const grab = async (path) => {
    const v = await get(path)
    if (v !== undefined) data[path] = v
    return v
  }
  const me = await grab('/api/me')
  for (const p of ['/api/dashboard', '/api/sessions', '/api/participants', '/api/groups', '/api/organizations',
    '/api/tests', '/api/qualities', '/api/grid-options', '/api/settings', '/api/contact-messages']) await grab(p)
  for (const s of data['/api/sessions'] ?? []) {
    await grab(`/api/sessions/${s.id}`)
    await grab(`/api/sessions/${s.id}/entry`)
    await grab(`/api/sessions/${s.id}/groups`)
    await grab(`/api/sessions/${s.id}/participants`)
  }
  for (const g of data['/api/groups'] ?? []) await grab(`/api/groups/${g.id}/members`)
  for (const p of data['/api/participants'] ?? []) {
    await grab(`/api/participants/${p.id}`)
    await grab(`/api/participants/${p.id}/sheet`)
  }
  for (const t of data['/api/tests'] ?? []) await grab(`/api/tests/${t.id}`)
  out.users[role] = { me, data }
}
for (const p of ['/api/progress', `/api/p/${PUBLIC_TOKEN}`, `/api/p/${PUBLIC_TOKEN}/sheet`, `/api/p/${PUBLIC_TOKEN}/history`]) {
  const r = await fetch(`${BASE}${p}`)
  if (r.ok) out.public[p] = await r.json()
}
writeFileSync(new URL('../src/demo/fixtures.json', import.meta.url), JSON.stringify(out))
console.log('fixtures:', Object.entries(out.users).map(([r, u]) => `${r}=${Object.keys(u.data).length}`).join(' '))
