import { useEffect, useState } from 'react'
import { apiFetch } from './client'

/** GET /api/settings : paramètres du site + date et auteur de la dernière modification. */
export function fetchSettings() {
  return apiFetch('/api/settings')
}

/** PUT /api/settings : tous les paramètres d'un coup (admin Ligue). */
export async function updateSettings(values) {
  await apiFetch('/api/settings', { method: 'PUT', body: values })
  cache = null
}

// Une seule requête pour toutes les pages (pied de page) ; vidé après une
// modification pour que le nouveau texte s'affiche.
let cache = null

/** Paramètres du site pour l'affichage (null pendant le chargement ou en cas d'erreur). */
export function useSiteSettings() {
  const [settings, setSettings] = useState(null)
  useEffect(() => {
    let cancelled = false
    if (!cache) cache = fetchSettings().catch(() => (cache = null))
    cache.then((s) => !cancelled && setSettings(s))
    return () => {
      cancelled = true
    }
  }, [])
  return settings?.values ?? null
}
