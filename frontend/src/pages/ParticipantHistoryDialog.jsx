import { fetchParticipantHistory } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog from '../components/Dialog'
import LineChart from '../components/LineChart'
import { unitLabel } from '../labels'

// Évolution des résultats d'un participant, un graphique par test (échelles
// différentes : jamais superposées). La même personne est reconnue par son
// nom et sa date de naissance d'une session à l'autre.
export default function ParticipantHistoryDialog({ participant, onClose }) {
  const { data, error } = useApi(() => fetchParticipantHistory(participant.id), [participant.id])

  return (
    <Dialog title={`Évolution de ${participant.first_name} ${participant.last_name}`} onClose={onClose}>
      {error && <Alert>Impossible de charger l'évolution</Alert>}
      {!data && !error && <p className="dialog__text">Chargement…</p>}
      {data && data.tests.length === 0 && <p className="dialog__text">Aucun résultat enregistré pour le moment.</p>}
      {data?.tests.map((t) => (
        <div key={t.id}>
          <LineChart
            title={`${t.name} (${unitLabel(t.unit)})${t.direction === 'lower_is_better' ? ' — plus bas = mieux' : ''}`}
            unit={unitLabel(t.unit)}
            points={t.points.map((p) => ({ date: p.date, label: p.session, value: p.performance }))}
          />
          {t.points.length === 1 && <p className="dialog__text">Un seul résultat : l'évolution apparaîtra dès un second passage.</p>}
        </div>
      ))}
    </Dialog>
  )
}
