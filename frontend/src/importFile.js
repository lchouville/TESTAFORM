// Lecture du fichier d'import des participants (CSV ou Excel) : le navigateur
// le transforme en lignes ; le serveur valide et normalise chaque valeur.

// Colonnes reconnues : clé envoyée au serveur, libellé du modèle, synonymes
// acceptés (comparés sans accent ni casse).
export const IMPORT_COLUMNS = [
  { key: 'last_name', label: 'Nom', required: true, aliases: ['nom', 'nomdefamille'] },
  { key: 'first_name', label: 'Prénom', required: true, aliases: ['prenom'] },
  { key: 'birth_date', label: 'Date de naissance', required: true, aliases: ['datedenaissance', 'naissance', 'datenaissance', 'ne', 'nele'] },
  { key: 'sex', label: 'Sexe', required: true, aliases: ['sexe', 'genre'] },
  { key: 'height_cm', label: 'Taille (cm)', required: true, aliases: ['taille', 'tailleencm', 'taillecm'] },
  { key: 'weight_kg', label: 'Poids (kg)', required: true, aliases: ['poids', 'poidskg', 'poidsenkg'] },
  { key: 'email', label: 'Email', aliases: ['email', 'mail', 'courriel', 'adresseemail'] },
  { key: 'structure', label: 'Structure', aliases: ['structure', 'club', 'etablissement', 'ecole'] },
  { key: 'group', label: 'Groupe / classe', aliases: ['groupe', 'classe', 'equipe', 'groupeclasse', 'groupeouclasse'] },
  { key: 'licensed', label: 'Licencié', aliases: ['licencie', 'licence', 'licenciee'] },
  { key: 'sport', label: 'Sport', aliases: ['sport', 'sportpratique'] },
]

const normalize = (s) =>
  String(s ?? '')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/\(.*?\)/g, '')
    .replace(/[^a-z0-9]/g, '')

const PARTICIPANT_EXAMPLE = ['Dupont', 'Léa', '12/03/2012', 'F', '152', '41,5', 'lea.dupont@example.com', 'AC Rouen', '6e B', 'oui', 'Athlétisme']

/** Modèle à télécharger : CSV avec séparateur « ; » et BOM (Excel français). */
export function templateCsv(columns = IMPORT_COLUMNS, example = PARTICIPANT_EXAMPLE) {
  return `\uFEFF${columns.map((c) => c.label).join(';')}\r\n${example.join(';')}\r\n`
}

/** Analyse un texte CSV (séparateur « ; », « , » ou tabulation détecté, guillemets gérés). */
export function parseCsv(text) {
  text = text.replace(/^﻿/, '')
  const firstLine = text.split(/\r?\n/, 1)[0]
  const delimiter = [';', '\t', ','].map((d) => [d, firstLine.split(d).length]).sort((a, b) => b[1] - a[1])[0][0]

  const rows = []
  let row = []
  let cell = ''
  let quoted = false
  for (let i = 0; i < text.length; i++) {
    const c = text[i]
    if (quoted) {
      if (c === '"' && text[i + 1] === '"') {
        cell += '"'
        i++
      } else if (c === '"') quoted = false
      else cell += c
    } else if (c === '"') quoted = true
    else if (c === delimiter) {
      row.push(cell)
      cell = ''
    } else if (c === '\n' || c === '\r') {
      if (c === '\r' && text[i + 1] === '\n') i++
      row.push(cell)
      rows.push(row)
      row = []
      cell = ''
    } else cell += c
  }
  if (cell !== '' || row.length) {
    row.push(cell)
    rows.push(row)
  }
  return rows
}

const pad = (n) => String(n).padStart(2, '0')

function cellText(v) {
  if (v === null || v === undefined) return ''
  if (v instanceof Date) return `${v.getUTCFullYear()}-${pad(v.getUTCMonth() + 1)}-${pad(v.getUTCDate())}`
  if (typeof v === 'boolean') return v ? 'oui' : 'non'
  return String(v).trim()
}

/** Lit un fichier .csv ou .xlsx et renvoie un tableau de lignes (tableaux de textes). */
export async function readTable(file) {
  if (/\.xlsx$/i.test(file.name)) {
    const { default: readXlsxFile } = await import('read-excel-file')
    return (await readXlsxFile(file)).map((r) => r.map(cellText))
  }
  return parseCsv(await file.text()).map((r) => r.map((c) => c.trim()))
}

/**
 * Associe les colonnes du tableau aux champs connus.
 * Renvoie { rows, lines, missing, ignored } : `rows` pour l'API, `lines` le numéro
 * de ligne dans le fichier de chaque entrée, `missing` les colonnes obligatoires
 * absentes, `ignored` les colonnes non reconnues.
 */
export function mapTable(table, columns = IMPORT_COLUMNS) {
  const [header = [], ...body] = table
  const index = {}
  const ignored = []
  header.forEach((h, i) => {
    const norm = normalize(h)
    const col = columns.find((c) => c.aliases.includes(norm))
    if (col && !(col.key in index)) index[col.key] = i
    else if (String(h).trim()) ignored.push(String(h).trim())
  })
  const missing = columns.filter((c) => c.required && !(c.key in index)).map((c) => c.label)

  const rows = []
  const lines = []
  body.forEach((cells, i) => {
    if (cells.every((c) => !c)) return // ligne vide
    rows.push(Object.fromEntries(columns.map((c) => [c.key, cells[index[c.key]] ?? ''])))
    lines.push(i + 2)
  })
  return { rows, lines, missing, ignored }
}
