import './Alert.css'

// Message d'erreur, ou d'avertissement non bloquant avec tone="warning".
export default function Alert({ tone = 'error', children }) {
  return (
    <div className={`alert alert--${tone}`} role={tone === 'warning' ? 'status' : 'alert'}>
      {children}
    </div>
  )
}
