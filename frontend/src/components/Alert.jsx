import './Alert.css'

// Message d'erreur ; tone="warning" (avertissement non bloquant) ou
// tone="success" (confirmation) sont annoncés sans interrompre.
export default function Alert({ tone = 'error', children }) {
  return (
    <div className={`alert alert--${tone}`} role={tone === 'error' ? 'alert' : 'status'}>
      {children}
    </div>
  )
}
