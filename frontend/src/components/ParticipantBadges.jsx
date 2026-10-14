import { PARTICIPANT_STATUS } from '../labels'
import Badge from './Badge'

// Statut de test d'un participant (testé dès qu'il a un résultat).
export function ParticipantStatus({ tested }) {
  const s = PARTICIPANT_STATUS[tested ? 'tested' : 'pending']
  return <Badge tone={s.tone}>{s.label}</Badge>
}

// Badge d'âge : catégorie club (U14…) quand elle existe, sinon l'âge.
export function AgeBadge({ participant: p }) {
  return <Badge>{p.age_label || `${p.age} ans`}</Badge>
}
