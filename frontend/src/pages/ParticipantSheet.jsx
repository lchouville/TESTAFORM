import { fetchParticipantSheet } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Badge from '../components/Badge'
import Panel, { PageHead } from '../components/Panel'
import StatCard, { StatGrid } from '../components/StatCard'
import { unitLabel } from '../labels'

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
  const { participant, stars, qualities } = data

  return (
    <>
      <PageHead
        title={`${participant.first_name} ${participant.last_name}`}
        subtitle={`Fiche de résultats — ${participant.session}`}
      />
      {stars != null && (
        <StatGrid>
          <StatCard
            label="Évaluation globale"
            value={<span role="img" aria-label={`${stars} étoiles sur 5`}>{'★'.repeat(stars)}{'☆'.repeat(5 - stars)}</span>}
            icon="check"
            tone="gold"
          />
        </StatGrid>
      )}
      {qualities.length === 0 && <Panel>Aucun test passé pour le moment.</Panel>}
      {qualities.map((q) => (
        <Panel key={q.name} title={q.name} actions={<Level level={q.level} />}>
          {q.tests.map((t) => (
            <div key={t.name} style={{ padding: '8px 0' }}>
              <strong>{t.name}</strong> : {t.performance} {unitLabel(t.unit)} <Level level={t.level} />
              {t.recommendation && <p>{t.recommendation}</p>}
            </div>
          ))}
        </Panel>
      ))}
    </>
  )
}
