// Thème de l'interface : 'system' (suit le système), 'light' ou 'dark'.
// Préférence de l'appareil, gardée dans le navigateur. Le script en ligne
// d'index.html l'applique avant le premier affichage (pas de flash blanc).
const KEY = 'testaform-theme'

export const THEMES = [
  { value: 'system', label: 'Système', hint: 'Suit le réglage de l’appareil' },
  { value: 'light', label: 'Clair' },
  { value: 'dark', label: 'Sombre' },
]

export function getTheme() {
  try {
    const t = localStorage.getItem(KEY)
    return t === 'light' || t === 'dark' ? t : 'system'
  } catch {
    return 'system'
  }
}

export function setTheme(theme) {
  const root = document.documentElement
  if (theme === 'light' || theme === 'dark') root.dataset.theme = theme
  else delete root.dataset.theme
  try {
    if (theme === 'system') localStorage.removeItem(KEY)
    else localStorage.setItem(KEY, theme)
  } catch {
    // stockage indisponible (navigation privée…) : le choix vaut pour cette page
  }
}
