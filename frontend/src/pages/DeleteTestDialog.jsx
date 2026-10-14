import { useState } from 'react'
import { deleteTest } from '../api/tests'
import Alert from '../components/Alert'
import Button from '../components/Button'
import Dialog from '../components/Dialog'

// Confirmation avant suppression : les barèmes du test partent avec lui.
export default function DeleteTestDialog({ test, onClose, onDeleted }) {
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  async function handleDelete() {
    setError(null)
    setLoading(true)
    try {
      await deleteTest(test.id)
      onDeleted()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <Dialog title="Supprimer le test" onClose={onClose}>
      {error && <Alert>{error}</Alert>}
      <p className="dialog__text">
        Supprimer définitivement « {test.name} »
        {test.rules > 0 && ` et ses ${test.rules} règle${test.rules > 1 ? 's' : ''} de barème`} ? Cette action est
        irréversible.
      </p>
      <div className="dialog__actions">
        <Button variant="secondary" onClick={onClose}>
          Annuler
        </Button>
        <Button icon="trash" onClick={handleDelete} disabled={loading}>
          {loading ? 'Suppression…' : 'Supprimer'}
        </Button>
      </div>
    </Dialog>
  )
}
