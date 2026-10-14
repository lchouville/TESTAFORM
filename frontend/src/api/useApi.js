import { useEffect, useState } from 'react'

/**
 * Charge une ressource au montage et à chaque changement de `deps`.
 * Renvoie { data, error } : data vaut null tant que la requête est en cours.
 */
export function useApi(load, deps = []) {
  const key = JSON.stringify(deps)
  const [state, setState] = useState({ key: null, data: null, error: null })

  useEffect(() => {
    let cancelled = false
    load()
      .then((data) => !cancelled && setState({ key, data, error: null }))
      .catch((error) => !cancelled && setState({ key, data: null, error }))
    return () => {
      cancelled = true
    }
    // `load` change à chaque rendu : seules les deps déclenchent un rechargement.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])

  // Résultat d'une ancienne requête (deps changées) : on est en chargement.
  return state.key === key ? state : { data: null, error: null }
}
