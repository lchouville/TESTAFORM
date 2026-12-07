// Menu latéral et liens précédent / suivant, construits depuis la liste
// ci-dessous : pour ajouter une page, créer le fichier HTML puis
// l'ajouter ici (l'ordre de la liste = l'ordre de lecture).
const PAGES = [
  { group: 'Démarrer', file: 'index.html', title: 'Accueil' },
  { group: 'Démarrer', file: 'demarrage.html', title: 'Lancer le projet' },
  { group: 'Démarrer', file: 'architecture.html', title: 'Architecture' },
  { group: 'Comprendre le code', file: 'backend.html', title: 'Backend Go' },
  { group: 'Comprendre le code', file: 'api.html', title: 'Référence de l’API' },
  { group: 'Comprendre le code', file: 'securite.html', title: 'Authentification & sécurité' },
  { group: 'Comprendre le code', file: 'base-de-donnees.html', title: 'Base de données' },
  { group: 'Comprendre le code', file: 'frontend.html', title: 'Frontend React' },
  { group: 'Contribuer', file: 'recettes.html', title: 'Recettes pas à pas' },
  { group: 'Contribuer', file: 'conventions.html', title: 'Conventions & Git' },
  { group: 'Contribuer', file: 'feuille-de-route.html', title: 'État & feuille de route' },
]

const current = location.pathname.split('/').pop() || 'index.html'
const index = PAGES.findIndex((p) => p.file === current)

const nav = document.getElementById('doc-nav')
let group = null
for (const page of PAGES) {
  if (page.group !== group) {
    group = page.group
    const h = document.createElement('h2')
    h.textContent = group
    nav.append(h)
  }
  const a = document.createElement('a')
  a.href = page.file
  a.textContent = page.title
  if (page.file === current) a.setAttribute('aria-current', 'page')
  nav.append(a)
}

if (index !== -1) {
  const pager = document.createElement('nav')
  pager.className = 'pager'
  pager.setAttribute('aria-label', 'Pages voisines')
  const link = (page, cls, label) => {
    if (!page) return document.createElement('span')
    const a = document.createElement('a')
    a.href = page.file
    a.className = cls
    a.innerHTML = `<small>${label}</small>`
    a.append(page.title)
    return a
  }
  pager.append(link(PAGES[index - 1], 'prev', '← Précédent'), link(PAGES[index + 1], 'next', 'Suivant →'))
  document.querySelector('main').append(pager)
}
