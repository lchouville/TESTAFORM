import { useEffect, useState } from 'react'

// Routage minimal par hash (#/sessions, #/tests/<id>/baremes) : pas de
// dépendance, pas de configuration serveur, et le rechargement de la page
// garde l'écran courant.
function readPath() {
  return window.location.hash.replace(/^#\/?/, '').split('/').filter(Boolean)
}

/** Segments de la route courante, ex. ['tests', '<id>', 'baremes']. */
export function useRoute() {
  const [path, setPath] = useState(readPath)

  useEffect(() => {
    const onChange = () => {
      setPath(readPath())
      window.scrollTo(0, 0)
    }
    window.addEventListener('hashchange', onChange)
    return () => window.removeEventListener('hashchange', onChange)
  }, [])

  return path
}

/** Lien interne : href('tests', id) → '#/tests/<id>'. */
export function href(...segments) {
  return `#/${segments.map(encodeURIComponent).join('/')}`
}
