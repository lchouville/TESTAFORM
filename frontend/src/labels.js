// Libellés français et couleurs de badge des valeurs renvoyées par l'API
// (enums de la base, en anglais).

export const SESSION_STATUS = {
  draft: { label: 'Planifiée', tone: 'blue' },
  in_progress: { label: 'En cours', tone: 'gold' },
  closed: { label: 'Terminée', tone: 'navy' },
}

export const SESSION_CATEGORY = {
  event: 'Événementiel',
  group: 'Groupe',
  education: 'Éducation',
}

export const PARTICIPANT_STATUS = {
  tested: { label: 'Testé', tone: 'navy' },
  pending: { label: 'En attente', tone: 'gold' },
}

// Une couleur par qualité physique (badge des cartes de test).
const QUALITY_TONES = {
  Endurance: 'navy',
  Force: 'red',
  Vitesse: 'grey',
  Coordination: 'blue',
  Souplesse: 'blue',
  Équilibre: 'gold',
}
export function qualityTone(quality) {
  return QUALITY_TONES[quality] ?? 'grey'
}

const UNITS = { nbre: 'Nombre', sec: 'Secondes', cm: 'Centimètres', m: 'Mètres', kg: 'Kilogrammes' }
export function unitLabel(unit) {
  return UNITS[unit] ?? unit
}

export const SEX = { M: 'Homme', F: 'Femme' }

const dateFormat = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'short', year: 'numeric' })

/** '2026-09-12' → '12 sept. 2026' (sans décalage de fuseau). */
export function formatDate(iso) {
  const [y, m, d] = iso.split('-').map(Number)
  return dateFormat.format(new Date(y, m - 1, d))
}

/** Valeur numérique sans zéros inutiles : 15.00 → '15', 5.3 → '5,3'. */
export function formatNumber(value) {
  return Number(value).toLocaleString('fr-FR', { maximumFractionDigits: 2 })
}

/** Options de filtre des tranches d'âge présentes ('6-10', '11-18'…), dans l'ordre des âges. */
export function ageBandOptions(codes) {
  return [...new Set(codes)]
    .sort((a, b) => parseInt(a) - parseInt(b))
    .map((code) => ({ value: code, label: `${code} ans` }))
}

const fold = (s) => s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()

/**
 * Recherche par début de mot (ponctuation et tirets valent un espace) : chaque
 * mot saisi doit être le début d'un mot de l'un des textes (« th » trouve Thomas,
 * pas Nathan ; sans accent ni casse ; « jean-pierre » est lu comme deux mots).
 */
export function matchesWords(query, ...texts) {
  const words = fold(texts.join(' ')).split(/[^a-z0-9]+/).filter(Boolean)
  return fold(query).split(/[^a-z0-9]+/).filter(Boolean).every((q) => words.some((w) => w.startsWith(q)))
}

/** « 12,5 » ou « 12.5 » → 12.5 ; '' → null ; texte invalide → NaN. */
export function parsePerformance(text) {
  const t = text.trim().replace(',', '.')
  return t === '' ? null : /^\d+(\.\d+)?$/.test(t) ? Number(t) : NaN
}
