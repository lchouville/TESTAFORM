import { beforeEach, describe, expect, it } from 'vitest'
import { ApiError } from '../api/client'
import { demoFetch, DEMO_ROLES } from './demoApi'

describe('demoFetch', () => {
  beforeEach(() => {
    sessionStorage.clear()
    localStorage.clear()
  })

  it('refuses the session until test/test is used', async () => {
    await expect(demoFetch('/api/me')).rejects.toMatchObject({ status: 401 })
    await expect(demoFetch('/api/login', { method: 'POST', body: { email: 'x', password: 'y' } })).rejects.toBeInstanceOf(ApiError)
  })

  it('logs in with test/test as league admin, then serves GET fixtures', async () => {
    const me = await demoFetch('/api/login', { method: 'POST', body: { email: 'test', password: 'test' } })
    expect(me.role).toBe('league_admin')
    expect(await demoFetch('/api/me')).toEqual(me)
    expect(Array.isArray(await demoFetch('/api/sessions'))).toBe(true)
  })

  it('serves each role its own data and refuses what the role cannot see', async () => {
    await demoFetch('/api/login', { method: 'POST', body: { email: 'test', password: 'test' } })
    expect(DEMO_ROLES).toEqual(['league_admin', 'delegate_user', 'accountant_reader'])
    sessionStorage.setItem('demo-role', 'accountant_reader')
    expect((await demoFetch('/api/me')).role).toBe('accountant_reader')
    await expect(demoFetch('/api/tests')).rejects.toMatchObject({ status: 403 })
  })

  it('refuses every write except result entry', async () => {
    await demoFetch('/api/login', { method: 'POST', body: { email: 'test', password: 'test' } })
    await expect(demoFetch('/api/sessions', { method: 'POST', body: { name: 'x' } })).rejects.toMatchObject({ status: 403 })
    await expect(demoFetch('/api/sessions/1', { method: 'DELETE' })).rejects.toMatchObject({ status: 403 })
  })

  it('serves the public pages without a session', async () => {
    expect(await demoFetch('/api/progress')).toHaveProperty('sessions')
    expect(await demoFetch('/api/p/demo-participant-token')).toHaveProperty('first_name')
  })

  it('logs out', async () => {
    await demoFetch('/api/login', { method: 'POST', body: { email: 'test', password: 'test' } })
    expect(await demoFetch('/api/logout', { method: 'POST' })).toBeNull()
    await expect(demoFetch('/api/me')).rejects.toMatchObject({ status: 401 })
  })

  describe('result entry', () => {
    const login = () => demoFetch('/api/login', { method: 'POST', body: { email: 'test', password: 'test' } })
    const entryOf = async (status) => {
      for (const s of await demoFetch('/api/sessions')) {
        const e = await demoFetch(`/api/sessions/${s.id}/entry`)
        if (e.session.status === status && e.tests.length && e.participants.length) return e
      }
    }

    it('stores a result in the browser only, with a computed level, and serves it back', async () => {
      await login()
      const e = await entryOf('in_progress')
      const [p, t] = [e.participants[0], e.tests[0]]
      const res = await demoFetch(`/api/sessions/${e.session.id}/results`, {
        method: 'PUT',
        body: { participant_id: p.id, test_id: t.id, performance: 1000 },
      })
      expect(res).toMatchObject({ participant_id: p.id, test_id: t.id, performance: 1000 })
      const again = await demoFetch(`/api/sessions/${e.session.id}/entry`)
      expect(again.results.find((r) => r.participant_id === p.id && r.test_id === t.id)?.performance).toBe(1000)
      await demoFetch(`/api/sessions/${e.session.id}/results`, { method: 'PUT', body: { participant_id: p.id, test_id: t.id, performance: null } })
      const gone = await demoFetch(`/api/sessions/${e.session.id}/entry`)
      expect(gone.results.some((r) => r.participant_id === p.id && r.test_id === t.id && r.performance === 1000)).toBe(false)
    })

    it('refuses a finished session and a participant outside the session', async () => {
      await login()
      const closed = await entryOf('closed')
      await expect(
        demoFetch(`/api/sessions/${closed.session.id}/results`, {
          method: 'PUT',
          body: { participant_id: closed.participants[0].id, test_id: closed.tests[0].id, performance: 5 },
        }),
      ).rejects.toMatchObject({ status: 409 })
      const open = await entryOf('in_progress')
      await expect(
        demoFetch(`/api/sessions/${open.session.id}/results`, { method: 'PUT', body: { participant_id: 'nope', test_id: open.tests[0].id, performance: 5 } }),
      ).rejects.toMatchObject({ status: 400 })
    })

    it('simulates a network cut: the write fails like a dropped connection', async () => {
      await login()
      sessionStorage.setItem('demo-offline', '1')
      const e = await entryOf('in_progress')
      await expect(
        demoFetch(`/api/sessions/${e.session.id}/results`, { method: 'PUT', body: { participant_id: e.participants[0].id, test_id: e.tests[0].id, performance: 5 } }),
      ).rejects.toBeInstanceOf(TypeError)
    })
  })
})
