import { fetchParticipantHistory } from '../api/sessions'
import { useApi } from '../api/useApi'
import LineChart from '../components/LineChart'
import Panel from '../components/Panel'
import { unitLabel } from '../labels'
import './Public.css'

// « Mon évolution » sur la page du participant (#/p/<token>) : un graphique
// par test (unités différentes : jamais superposées). La même personne est
// reconnue par son nom et sa date de naissance d'une session à l'autre.
// Rien n'est affiché tant qu'un seul passage existe : il n'y a pas d'évolution.
export default function ParticipantHistory({ token }) {
  const { data } = useApi(() => fetchParticipantHistory(token), [token])
  const tests = data?.tests.filter((t) => t.points.length > 1)
  if (!tests?.length) return null

  return (
    <Panel title="Mon évolution">
      <div className="history">
        {tests.map((t) => (
          <LineChart
            key={t.id}
            title={`${t.name} (${unitLabel(t.unit)})${t.direction === 'lower_is_better' ? ' — plus bas = mieux' : ''}`}
            unit={unitLabel(t.unit)}
            points={t.points.map((p) => ({ date: p.date, label: p.session, value: p.performance }))}
          />
        ))}
      </div>
    </Panel>
  )
}
