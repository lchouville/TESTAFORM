import { useState } from 'react'
import Alert from './Alert'
import Button from './Button'
import Dialog from './Dialog'

// Confirmation d'une suppression : `onConfirm` fait l'appel API, `onDone`
// est appelé s'il réussit ; sinon l'erreur s'affiche dans la fenêtre.
export default function ConfirmDialog({ title, children, onConfirm, onClose, onDone }) {
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  async function handleConfirm() {
    setError(null)
    setLoading(true)
    try {
      await onConfirm()
      onDone()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <Dialog title={title} onClose={onClose}>
      {error && <Alert>{error}</Alert>}
      <p className="dialog__text">{children}</p>
      <div className="dialog__actions">
        <Button variant="secondary" onClick={onClose}>
          Annuler
        </Button>
        <Button icon="trash" onClick={handleConfirm} disabled={loading}>
          {loading ? 'Suppression…' : 'Supprimer'}
        </Button>
      </div>
    </Dialog>
  )
}
