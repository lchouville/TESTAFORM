import { beforeEach, describe, expect, it } from 'vitest'
import { ApiError } from '../api/client'
import { demoFetch, DEMO_ROLES } from './demoApi'

describe('demoFetch', () => {
  beforeEach(() => sessionStorage.clear())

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

  it('never writes: every non-GET call is refused', async () => {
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
})
