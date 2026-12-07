import { createAccessToken } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog from '../components/Dialog'

// Génère un nouveau lien d'accès pour le participant (l'ancien est révoqué)
// et l'affiche à copier.
// shortcut: pas de QR code (pas de lib), le lien se copie ou se colle dans un
// générateur de QR ; à ajouter si les remises papier se généralisent.
export default function AccessLinkDialog({ participant, onClose }) {
  const { data, error } = useApi(() => createAccessToken(participant.id))

  return (
    <Dialog title={`Lien de ${participant.first_name} ${participant.last_name}`} onClose={onClose}>
      {error && <Alert>Impossible de générer le lien</Alert>}
      {!data && !error && <p className="dialog__text">Génération…</p>}
      {data && (
        <>
          <p className="dialog__text">Nouveau lien personnel (l'ancien ne fonctionne plus) :</p>
          <input readOnly aria-label="Lien d'accès" value={data.url} onFocus={(e) => e.target.select()} style={{ width: '100%' }} />
        </>
      )}
    </Dialog>
  )
}
