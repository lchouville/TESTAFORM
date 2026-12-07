import { fetchParticipantSheet } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Badge from '../components/Badge'
import Panel from '../components/Panel'
import { unitLabel } from '../labels'
import './Public.css'

// Pastille de niveau : la couleur vient du barème (level.color).
function Level({ level }) {
  if (!level) return <Badge>Sans niveau</Badge>
  return (
    <Badge>
      <span style={{ color: level.color, marginRight: 4 }} aria-hidden="true">●</span>
      {level.label}
    </Badge>
  )
}

// Fiche de résultats d'un participant, ouverte par son lien personnel
// (#/p/<token>). shortcut: affichage seulement, pas d'export PDF ni de QR
// code, à ajouter avec l'envoi des fiches.
export default function ParticipantSheet({ token }) {
  const { data, error } = useApi(() => fetchParticipantSheet(token), [token])

  if (error) return <Alert>Fiche introuvable.</Alert>
  if (!data) return null
  const { stars, qualities } = data

  return (
    <>
      {stars != null && (
        <Panel title="Évaluation globale">
          <div className="sheet-empty">
            <div className="stars" role="img" aria-label={`${stars} étoiles sur 5`}>
              {'★'.repeat(stars)}
              <span className="stars__off">{'★'.repeat(5 - stars)}</span>
            </div>
          </div>
        </Panel>
      )}
      {qualities.length === 0 && (
        <Panel>
          <p className="sheet-empty">Aucun test passé pour le moment.</p>
        </Panel>
      )}
      {qualities.map((q) => (
        <Panel key={q.name} title={q.name} actions={<Level level={q.level} />}>
          <ul className="sheet-tests">
            {q.tests.map((t) => (
              <li key={t.name}>
                <div className="sheet-tests__name">{t.name}</div>
                <div className="sheet-tests__row">
                  <span className="sheet-tests__value">
                    {t.performance} {unitLabel(t.unit)}
                  </span>
                  <Level level={t.level} />
                </div>
                {t.recommendation && <p className="sheet-tests__reco">{t.recommendation}</p>}
              </li>
            ))}
          </ul>
        </Panel>
      ))}
    </>
  )
}
