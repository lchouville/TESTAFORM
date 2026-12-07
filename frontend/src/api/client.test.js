import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, apiFetch } from './client'

function mockFetch(status, body) {
  const fn = vi.fn().mockResolvedValue({
    status,
    ok: status >= 200 && status < 300,
    json: body === undefined ? () => Promise.reject(new Error('no body')) : () => Promise.resolve(body),
  })
  vi.stubGlobal('fetch', fn)
  return fn
}

afterEach(() => vi.unstubAllGlobals())

describe('apiFetch', () => {
  it('GET sans corps : pas de Content-Type, cookie same-origin', async () => {
    const fetch = mockFetch(200, { ok: true })
    expect(await apiFetch('/api/me')).toEqual({ ok: true })
    const [url, init] = fetch.mock.calls[0]
    expect(url).toBe('/api/me')
    expect(init).toMatchObject({ method: 'GET', credentials: 'same-origin', headers: undefined, body: undefined })
  })

  it('envoie toujours du JSON pour les écritures (défense CSRF du backend)', async () => {
    const fetch = mockFetch(201, { id: 'x' })
    await apiFetch('/api/sessions', { method: 'POST', body: { name: 'S' } })
    const init = fetch.mock.calls[0][1]
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' })
    expect(init.body).toBe('{"name":"S"}')

    // DELETE sans corps doit aussi porter le Content-Type
    await apiFetch('/api/sessions/1', { method: 'DELETE' })
    expect(fetch.mock.calls[1][1].headers).toEqual({ 'Content-Type': 'application/json' })
  })

  it('renvoie null sur 204', async () => {
    mockFetch(204)
    expect(await apiFetch('/api/logout', { method: 'POST' })).toBeNull()
  })

  it("lève une ApiError avec le message, le statut et les champs de l'API", async () => {
    mockFetch(400, { error: 'Date invalide', fields: { date: 'Date invalide' } })
    const err = await apiFetch('/api/sessions', { method: 'POST', body: {} }).catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ message: 'Date invalide', status: 400, fields: { date: 'Date invalide' } })
  })

  it("utilise un message par défaut quand l'erreur n'est pas du JSON", async () => {
    mockFetch(502)
    const err = await apiFetch('/api/x').catch((e) => e)
    expect(err).toMatchObject({ message: 'Erreur inattendue', status: 502, fields: {} })
  })
})
