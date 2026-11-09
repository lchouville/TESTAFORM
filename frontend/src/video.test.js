import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchPoster, parseVideo } from './video'

describe('parseVideo', () => {
  it.each([
    'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
    'https://youtu.be/dQw4w9WgXcQ',
    'https://m.youtube.com/shorts/dQw4w9WgXcQ',
    'https://www.youtube.com/embed/dQw4w9WgXcQ',
  ])('reconnaît YouTube : %s', (link) => {
    const v = parseVideo(link)
    expect(v).toMatchObject({ kind: 'embed', provider: 'YouTube' })
    expect(v.src).toContain('youtube-nocookie.com/embed/dQw4w9WgXcQ')
    expect(v.poster).toBe('https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg')
  })

  it('reprend le temps de départ YouTube', () => {
    expect(parseVideo('https://youtu.be/dQw4w9WgXcQ?t=1m30s').src).toContain('start=90')
    expect(parseVideo('https://youtu.be/dQw4w9WgXcQ?t=42').src).toContain('start=42')
    expect(parseVideo('https://youtu.be/dQw4w9WgXcQ').src).not.toContain('start=')
  })

  it('rejette un identifiant YouTube invalide', () => {
    expect(parseVideo('https://www.youtube.com/watch')).toBeNull()
    expect(parseVideo('https://www.youtube.com/watch?v=<script>')).toBeNull()
  })

  it('reconnaît Vimeo, avec le hash des vidéos non répertoriées', () => {
    expect(parseVideo('https://vimeo.com/123456')).toMatchObject({ provider: 'Vimeo', src: expect.stringContaining('player.vimeo.com/video/123456') })
    expect(parseVideo('https://vimeo.com/123456/abcdef12').src).toContain('h=abcdef12')
    expect(parseVideo('https://player.vimeo.com/video/123456?h=abc123').src).toContain('h=abc123')
    expect(parseVideo('https://vimeo.com/about')).toBeNull()
  })

  it('reconnaît Dailymotion', () => {
    expect(parseVideo('https://www.dailymotion.com/video/x8abc12').src).toBe('https://www.dailymotion.com/embed/video/x8abc12?autoplay=1')
    expect(parseVideo('https://dai.ly/x8abc12').provider).toBe('Dailymotion')
  })

  it('reconnaît les fichiers vidéo directs', () => {
    expect(parseVideo('https://cdn.example.org/clip.mp4')).toEqual({ kind: 'file', provider: null, src: 'https://cdn.example.org/clip.mp4', poster: null })
    expect(parseVideo('https://cdn.example.org/clip.WEBM')?.kind).toBe('file')
  })

  it.each([
    ['lien quelconque', 'https://example.org/page'],
    ['protocole dangereux', 'javascript:alert(1)'],
    ['protocole ftp', 'ftp://example.org/clip.mp4'],
    ['pas une URL', 'pas un lien'],
    ['vide', ''],
  ])('renvoie null : %s', (_, link) => {
    expect(parseVideo(link)).toBeNull()
  })
})

describe('fetchPoster', () => {
  afterEach(() => vi.unstubAllGlobals())
  const video = { poster: null, posterApi: { url: 'https://api.test/v', field: 'thumb' } }

  it("renvoie l'aperçu fixe sans appel réseau", async () => {
    const fetch = vi.fn()
    vi.stubGlobal('fetch', fetch)
    expect(await fetchPoster({ poster: 'https://i.ytimg.com/a.jpg' })).toBe('https://i.ytimg.com/a.jpg')
    expect(fetch).not.toHaveBeenCalled()
  })

  it("lit la vignette de l'API et n'accepte que du https", async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => ({ thumb: 'https://img.test/t.jpg' }) }))
    expect(await fetchPoster(video)).toBe('https://img.test/t.jpg')
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => ({ thumb: 'javascript:alert(1)' }) }))
    expect(await fetchPoster(video)).toBeNull()
  })

  it("renvoie null si l'API échoue", async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false }))
    expect(await fetchPoster(video)).toBeNull()
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('réseau')))
    expect(await fetchPoster(video)).toBeNull()
  })
})
