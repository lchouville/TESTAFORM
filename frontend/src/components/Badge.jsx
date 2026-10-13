import './Badge.css'

// Pastille de statut. tone : blue | gold | navy | red | grey.
export default function Badge({ tone = 'grey', children }) {
  return <span className={`badge badge--${tone}`}>{children}</span>
}
