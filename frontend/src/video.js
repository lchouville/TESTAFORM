// Transforme le lien vidéo d'un test en source lisible dans la page.
// Plateformes reconnues : YouTube, Vimeo, Dailymotion, et les fichiers
// vidéo directs (.mp4, .webm, .ogg). Pour tout autre lien, renvoie null :
// la page affiche alors un simple lien vers la vidéo.
//
// `poster` est l'image d'aperçu affichée avant la lecture, quand la
// plateforme la donne par une URL fixe (YouTube). Vimeo et Dailymotion
// n'en ont pas de directe : la vignette se demande à leur API publique
// (`posterApi`, voir fetchPoster).

const FILE_EXT = /\.(mp4|webm|ogv|ogg|mov)$/i

// "1m30s", "90s" ou "90" -> 90 (paramètre t= de YouTube)
function seconds(value) {
  if (!value) return 0
  if (/^\d+$/.test(value)) return Number(value)
  const m = value.match(/^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/)
  return m ? Number(m[1] ?? 0) * 3600 + Number(m[2] ?? 0) * 60 + Number(m[3] ?? 0) : 0
}

function youtube(url, host) {
  let id = null
  if (host === 'youtu.be') id = url.pathname.slice(1).split('/')[0]
  else if (url.pathname === '/watch') id = url.searchParams.get('v')
  else id = url.pathname.match(/^\/(?:embed|shorts|live)\/([^/]+)/)?.[1]
  if (!id || !/^[\w-]{6,20}$/.test(id)) return null

  // youtube-nocookie : pas de cookie de suivi tant que la vidéo n'est pas lue
  const embed = new URL(`https://www.youtube-nocookie.com/embed/${id}`)
  embed.searchParams.set('autoplay', '1')
  embed.searchParams.set('rel', '0')
  const start = seconds(url.searchParams.get('t') ?? url.searchParams.get('start'))
  if (start) embed.searchParams.set('start', String(start))
  // hqdefault existe pour toutes les vidéos (maxresdefault non)
  return { kind: 'embed', provider: 'YouTube', src: embed.href, poster: `https://i.ytimg.com/vi/${id}/hqdefault.jpg` }
}

function vimeo(url) {
  // vimeo.com/123, vimeo.com/123/abcdef (vidéo non répertoriée),
  // player.vimeo.com/video/123?h=abcdef
  const m = url.pathname.match(/^\/(?:video\/)?(\d+)(?:\/([\da-f]+))?/)
  if (!m) return null
  const embed = new URL(`https://player.vimeo.com/video/${m[1]}`)
  const hash = m[2] ?? url.searchParams.get('h')
  if (hash) embed.searchParams.set('h', hash)
  embed.searchParams.set('autoplay', '1')
  embed.searchParams.set('dnt', '1')
  return {
    kind: 'embed',
    provider: 'Vimeo',
    src: embed.href,
    poster: null,
    posterApi: {
      url: `https://vimeo.com/api/oembed.json?width=960&url=${encodeURIComponent(url.href)}`,
      field: 'thumbnail_url',
    },
  }
}

function dailymotion(url, host) {
  const id = host === 'dai.ly' ? url.pathname.slice(1) : url.pathname.match(/^\/(?:embed\/)?video\/([\da-z]+)/i)?.[1]
  if (!id || !/^[\da-z]+$/i.test(id)) return null
  return {
    kind: 'embed',
    provider: 'Dailymotion',
    src: `https://www.dailymotion.com/embed/video/${id}?autoplay=1`,
    // pas /thumbnail/video/<id> : c'est une redirection, vers une page
    // HTML (et non une image) quand la vidéo n'existe pas
    poster: null,
    posterApi: { url: `https://api.dailymotion.com/video/${id}?fields=thumbnail_720_url`, field: 'thumbnail_720_url' },
  }
}

export function parseVideo(link) {
  let url
  try {
    url = new URL(link)
  } catch {
    return null
  }
  if (url.protocol !== 'https:' && url.protocol !== 'http:') return null

  const host = url.hostname.replace(/^(www|m)\./, '')
  if (host === 'youtube.com' || host === 'youtube-nocookie.com' || host === 'youtu.be') return youtube(url, host)
  if (host === 'vimeo.com' || host === 'player.vimeo.com') return vimeo(url)
  if (host === 'dailymotion.com' || host === 'dai.ly') return dailymotion(url, host)
  if (FILE_EXT.test(url.pathname)) return { kind: 'file', provider: null, src: url.href, poster: null }
  return null
}

// Vignette Vimeo / Dailymotion via leur API publique (CORS ouvert). null si
// la vidéo est privée, supprimée, ou si l'appel échoue : la couverture
// reste alors unie.
export async function fetchPoster(video) {
  if (video.poster || !video.posterApi) return video.poster
  try {
    const res = await fetch(video.posterApi.url)
    if (!res.ok) return null
    const value = (await res.json())[video.posterApi.field]
    return typeof value === 'string' && value.startsWith('https://') ? value : null
  } catch {
    return null
  }
}
