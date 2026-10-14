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

// Filtre à choix unique. options = [{ value, label }] ; '' = tous.
export function FilterSelect({ label, value, onChange, options, allLabel = 'Tous' }) {
  return (
    <label className="filter-select">
      <Icon name="filter" />
      <span className="visually-hidden">{label}</span>
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">{`${label} : ${allLabel.toLowerCase()}`}</option>
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </label>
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
