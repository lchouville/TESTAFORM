import './Panel.css'

// Carte blanche posée sur le fond. Avec `title`, ajoute l'en-tête de bloc
// (titre + actions) des maquettes ; sans, c'est une simple surface.
export default function Panel({ title, actions, children, className = '', as: Tag = 'section' }) {
  return (
    <Tag className={`panel ${className}`}>
      {title && (
        <div className="panel__head">
          <h2>{title}</h2>
          {actions && <div className="panel__actions">{actions}</div>}
        </div>
      )}
      {children}
    </Tag>
  )
}

export function PageHead({ title, subtitle, actions }) {
  return (
    <Panel className="page-head" as="div">
      <div className="page-head__top">
        <h1>{title}</h1>
        {actions}
      </div>
      {subtitle && <p>{subtitle}</p>}
    </Panel>
  )
}
