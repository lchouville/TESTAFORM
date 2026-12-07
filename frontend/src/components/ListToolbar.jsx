import { useEffect, useRef } from 'react'
import Icon from './Icon'
import './ListToolbar.css'

// En-tête des blocs liste : recherche à gauche, filtres et actions à droite.
export default function ListToolbar({ children, actions }) {
  return (
    <div className="panel__head list-toolbar">
      {children}
      {actions && <div className="panel__actions">{actions}</div>}
    </div>
  )
}

export function SearchBox({ label, value, onChange }) {
  return (
    <label className="search-box">
      <Icon name="search" />
      <span className="visually-hidden">{label}</span>
      <input type="search" placeholder={`${label}…`} value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}

// Filtre à choix multiple (cases à cocher dans un menu <details>).
// options = [{ value, label }], value = valeurs cochées ; [] = tous.
export function FilterSelect({ label, value, onChange, options, allLabel = 'Tous' }) {
  const ref = useRef(null)

  // Fermeture au clic en dehors ou à Échap, comme un menu natif.
  useEffect(() => {
    function close(event) {
      const menu = ref.current
      if (!menu?.open) return
      if (event.type === 'keydown' ? event.key === 'Escape' : !menu.contains(event.target)) {
        menu.open = false
        if (event.type === 'keydown') menu.querySelector('summary').focus()
      }
    }
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', close)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', close)
    }
  }, [])

  const selected = options.filter((o) => value.includes(o.value))
  const summary =
    selected.length === 0 ? allLabel.toLowerCase() : selected.length === 1 ? selected[0].label : `${selected.length} choix`

  function toggle(v) {
    onChange(value.includes(v) ? value.filter((x) => x !== v) : [...value, v])
  }

  return (
    <details className="filter-select" ref={ref}>
      <summary>
        <Icon name="filter" />
        {label} : {summary}
      </summary>
      <div className="filter-select__menu">
        {options.map((o) => (
          <label key={o.value} className="filter-select__option">
            <input type="checkbox" checked={value.includes(o.value)} onChange={() => toggle(o.value)} />
            {o.label}
          </label>
        ))}
        {value.length > 0 && (
          <button type="button" className="filter-select__reset" onClick={() => onChange([])}>
            Tout afficher
          </button>
        )}
      </div>
    </details>
  )
}

// Compteur sous la liste (« 7 sessions »).
export function ListCount({ count, singular, plural }) {
  return (
    <p className="list-count">
      {count} {count > 1 ? plural : singular}
    </p>
  )
}
