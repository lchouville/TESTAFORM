import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from './client'
import { dequeue, dismissRejected, enqueue, flush, getState, isRetryable, queued, resetOutbox, subscribe } from './outbox'

const item = (over = {}) => ({ sessionId: 's1', participantId: 'p1', testId: 't1', performance: 10, ...over })

describe('outbox', () => {
  beforeEach(() => resetOutbox())

  it('treats network, server and auth errors as retryable, other 4xx as final', () => {
    expect(isRetryable(new TypeError('Failed to fetch'))).toBe(true)
    expect(isRetryable(new ApiError('x', 503))).toBe(true)
    expect(isRetryable(new ApiError('x', 401))).toBe(true)
    expect(isRetryable(new ApiError('x', 429))).toBe(true)
    expect(isRetryable(new ApiError('x', 400))).toBe(false)
    expect(isRetryable(new ApiError('x', 409))).toBe(false)
  })

  it('keeps one entry per cell: the last value wins', () => {
    enqueue(item())
    enqueue(item({ performance: 12 }))
    enqueue(item({ participantId: 'p2' }))
    expect(getState().queue).toHaveLength(2)
    expect(queued('s1|p1|t1').performance).toBe(12)
  })

  it('removes an entry that finally got through directly', () => {
    enqueue(item())
    dequeue('s1|p1|t1')
    expect(getState().queue).toHaveLength(0)
  })

  it('survives a page reload (persisted in localStorage)', () => {
    enqueue(item())
    expect(JSON.parse(localStorage.getItem('testaform-outbox')).queue).toHaveLength(1)
  })

  it('sends in order, empties the queue and reports each result', async () => {
    enqueue(item())
    enqueue(item({ participantId: 'p2', performance: null }))
    const send = vi.fn().mockResolvedValue({ level: { label: 'Bien' } })
    const events = []
    const off = subscribe((e) => events.push(e))
    await flush(send)
    off()
    expect(send.mock.calls.map(([i]) => i.participantId)).toEqual(['p1', 'p2'])
    expect(getState().queue).toHaveLength(0)
    expect(events.filter((e) => e.type === 'sent').map((e) => e.key)).toEqual(['s1|p1|t1', 's1|p2|t1'])
  })

  it('stops at the first retryable error and keeps the rest queued', async () => {
    enqueue(item())
    enqueue(item({ participantId: 'p2' }))
    const send = vi.fn().mockRejectedValue(new TypeError('Failed to fetch'))
    await flush(send)
    expect(send).toHaveBeenCalledTimes(1)
    expect(getState().queue).toHaveLength(2)
  })

  it('drops a refused entry into rejected with the message, and goes on', async () => {
    enqueue(item())
    enqueue(item({ participantId: 'p2' }))
    const send = vi.fn().mockRejectedValueOnce(new ApiError('Cette session est terminée', 409)).mockResolvedValue({})
    await flush(send)
    expect(getState().queue).toHaveLength(0)
    expect(getState().rejected).toEqual([expect.objectContaining({ participantId: 'p1', message: 'Cette session est terminée' })])
    dismissRejected()
    expect(getState().rejected).toHaveLength(0)
  })

  it('does not run two flushes at once', async () => {
    enqueue(item())
    let release
    const send = vi.fn(() => new Promise((r) => (release = r)))
    const first = flush(send)
    await flush(send)
    release({})
    await first
    expect(send).toHaveBeenCalledTimes(1)
  })
})
