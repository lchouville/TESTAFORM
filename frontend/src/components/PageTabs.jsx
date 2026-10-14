import './PageTabs.css'

// Onglets de niveau page (ex. Description / Barèmes d'un test) : de vrais
// liens, pour que chaque onglet ait son adresse et survive au rechargement.
export default function PageTabs({ tabs, current }) {
  return (
    <nav className="page-tabs" aria-label="Sections de la page">
      {tabs.map((t) => (
        <a key={t.id} href={t.href} className={t.id === current ? 'is-active' : undefined} aria-current={t.id === current ? 'page' : undefined}>
          {t.label}
        </a>
      ))}
    </nav>
  )
}
