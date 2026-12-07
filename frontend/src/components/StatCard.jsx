import Icon from './Icon'
import './StatCard.css'

// Chiffre clé du tableau de bord. tone : red | navy | blue | gold.
export default function StatCard({ value, label, icon, tone = 'red' }) {
  return (
    <div className="stat-card">
      <div>
        <div className="stat-card__value">{value}</div>
        <div className="stat-card__label">{label}</div>
      </div>
      <div className={`stat-card__icon stat-card__icon--${tone}`}>
        <Icon name={icon} />
      </div>
    </div>
  )
}

export function StatGrid({ children }) {
  return <div className="stat-grid">{children}</div>
}
