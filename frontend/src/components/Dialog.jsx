import { useEffect, useRef } from 'react'
import Button from './Button'
import './Dialog.css'

// Fenêtre modale (élément <dialog> natif : focus piégé, Échap et fond
// gérés par le navigateur). Montée seulement quand elle doit s'afficher.
export default function Dialog({ title, onClose, children }) {
  const ref = useRef(null)

  useEffect(() => {
    ref.current.showModal()
  }, [])

  return (
    <dialog ref={ref} className="dialog" aria-labelledby="dialog-title" onClose={onClose}>
      <div className="dialog__head">
        <h2 id="dialog-title">{title}</h2>
        <Button variant="ghost" icon="close" aria-label="Fermer" onClick={() => ref.current.close()} />
      </div>
      {children}
    </dialog>
  )
}

// Ligne de deux champs côte à côte (empilés sur mobile).
export function FieldRow({ children }) {
  return <div className="dialog__row">{children}</div>
}

// Pied de formulaire : Annuler + bouton d'envoi.
export function DialogActions({ onCancel, submitLabel, loading }) {
  return (
    <div className="dialog__actions">
      <Button variant="secondary" onClick={onCancel}>
        Annuler
      </Button>
      <Button type="submit" icon="check" disabled={loading}>
        {loading ? 'Enregistrement…' : submitLabel}
      </Button>
    </div>
  )
}
