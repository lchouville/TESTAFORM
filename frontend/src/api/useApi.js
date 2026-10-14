import { useEffect, useState } from 'react'

/**
 * Charge une ressource au montage et à chaque changement de `deps`.
 * Renvoie { data, error, reload } : data vaut null tant que la requête est
 * en cours ; reload() relance la requête en gardant les données affichées.
 */
export function useApi(load, deps = []) {
  const [version, setVersion] = useState(0)
  const depsKey = JSON.stringify(deps)
  const key = `${depsKey}#${version}`
  const [state, setState] = useState({ key: null, depsKey: null, data: null, error: null })

  useEffect(() => {
    let cancelled = false
    load()
      .then((data) => !cancelled && setState({ key, depsKey, data, error: null }))
      .catch((error) => !cancelled && setState({ key, depsKey, data: null, error }))
    return () => {
      cancelled = true
    }
    // `load` change à chaque rendu : seules les deps déclenchent un rechargement.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])

  const reload = () => setVersion((v) => v + 1)
  // Résultat d'une ancienne requête : si les deps ont changé on est en
  // chargement, si c'est un reload on garde l'ancienne liste en attendant.
  if (state.depsKey === depsKey) return { data: state.data, error: state.error, reload }
  return { data: null, error: null, reload }
}
