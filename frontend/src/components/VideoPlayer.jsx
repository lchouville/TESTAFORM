import { useEffect, useMemo, useState } from 'react'
import { fetchPoster, parseVideo } from '../video'
import Icon from './Icon'
import './VideoPlayer.css'

// Vidéo lue dans la page. Pour YouTube / Vimeo / Dailymotion, seule
// l'image d'aperçu est chargée à l'affichage ; le lecteur tiers (scripts,
// cookies) n'est chargé qu'au clic sur « Lire ». Un lien non reconnu
// reste un simple lien vers la vidéo.
//
// Le parent passe key={url} : un nouveau lien repart d'un état neuf.
export default function VideoPlayer({ url, title }) {
  const [playing, setPlaying] = useState(false)
  const video = useMemo(() => parseVideo(url), [url])
  // vignette Vimeo / Dailymotion, obtenue après coup par leur API
  const [fetchedPoster, setFetchedPoster] = useState(null)
  // image d'aperçu introuvable (vidéo supprimée…) : couverture unie
  const [posterBroken, setPosterBroken] = useState(false)
  const poster = posterBroken ? null : (video?.poster ?? fetchedPoster)

  useEffect(() => {
    if (!video?.posterApi) return
    let cancelled = false
    fetchPoster(video).then((p) => !cancelled && setFetchedPoster(p))
    return () => {
      cancelled = true
    }
  }, [video])

  if (!video) {
    return (
      <p className="panel__body">
        <a href={url} target="_blank" rel="noopener noreferrer">
          Voir le test en vidéo<span className="visually-hidden"> (nouvel onglet)</span>
        </a>
      </p>
    )
  }

  return (
    <div className="video-player">
      <div className="video-player__frame">
        {video.kind === 'file' ? (
          // preload="metadata" + #t=0.1 : le navigateur ne télécharge que
          // le début du fichier, de quoi afficher la première image
          <video src={`${video.src}#t=0.1`} controls preload="metadata" aria-label={title} />
        ) : playing ? (
          <iframe
            src={video.src}
            title={title}
            allow="autoplay; encrypted-media; fullscreen; picture-in-picture"
            allowFullScreen
            referrerPolicy="strict-origin-when-cross-origin"
          />
        ) : (
          <button
            type="button"
            className={poster ? 'video-player__cover has-poster' : 'video-player__cover'}
            onClick={() => setPlaying(true)}
          >
            {poster && <img src={poster} alt="" loading="lazy" onError={() => setPosterBroken(true)} />}
            <span className="video-player__play">
              <Icon name="play" />
            </span>
            <span className="video-player__label">
              Lire la vidéo<span className="visually-hidden"> : {title}</span>
            </span>
            <span className="video-player__note">La vidéo est hébergée sur {video.provider}</span>
          </button>
        )}
      </div>
      <p className="video-player__source">
        <a href={url} target="_blank" rel="noopener noreferrer">
          Ouvrir {video.provider ? `sur ${video.provider}` : 'le fichier'}
          <span className="visually-hidden"> (nouvel onglet)</span>
        </a>
      </p>
    </div>
  )
}
