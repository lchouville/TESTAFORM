import Icon from './Icon'
import './ItemCard.css'

// Grille de cartes des pages liste (sessions, participants, tests) :
// 1 colonne sur mobile, 2 puis 3 sur grand écran.
export function ItemGrid({ children, empty }) {
  const hasItems = Array.isArray(children) ? children.length > 0 : Boolean(children)
  if (!hasItems) return <p className="item-grid__empty">{empty}</p>
  return <div className="item-grid">{children}</div>
}

// Carte : titre (+ badge), sous-ligne, statut à droite. Avec `href`, toute
// la carte est un lien (icône « voir » en bout de ligne).
export default function ItemCard({ title, tag, sub, status, href }) {
  const content = (
    <>
      <div className="item-card__main">
        <div className="item-card__title">
          {title} {tag}
        </div>
        {sub && <div className="item-card__sub">{sub}</div>}
      </div>
      <div className="item-card__meta">
        {status}
        {href && (
          <span className="item-card__go" aria-hidden="true">
            <Icon name="eye" />
          </span>
        )}
      </div>
    </>
  )

  return href ? (
    <a className="item-card item-card--link" href={href}>
      {content}
    </a>
  ) : (
    <div className="item-card">{content}</div>
  )
}
