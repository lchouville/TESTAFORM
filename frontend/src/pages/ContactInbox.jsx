import { useState } from 'react'
import { deleteContactMessage, fetchContactMessages, setContactMessageStatus } from '../api/contact'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Badge from '../components/Badge'
import Button from '../components/Button'
import ConfirmDialog from '../components/ConfirmDialog'
import ListToolbar, { FilterSelect, ListCount } from '../components/ListToolbar'
import Panel from '../components/Panel'

const STATUS = {
  new: { label: 'Nouveau', tone: 'red' },
  handled: { label: 'Traité', tone: 'grey' },
}
const STATUS_OPTIONS = Object.entries(STATUS).map(([value, s]) => ({ value, label: s.label }))
const dateTimeFormat = new Intl.DateTimeFormat('fr-FR', { dateStyle: 'medium', timeStyle: 'short' })

// Messages reçus par le formulaire de contact (admin Ligue).
export default function ContactInbox() {
  const { data, error, reload } = useApi(fetchContactMessages)
  // Par défaut, seuls les messages à traiter.
  const [status, setStatus] = useState(['new'])
  const [actionError, setActionError] = useState(null)
  const [deleting, setDeleting] = useState(null)

  const messages = (data ?? []).filter((m) => !status.length || status.includes(m.status))
  const unread = (data ?? []).filter((m) => m.status === 'new').length

  async function toggle(m) {
    setActionError(null)
    try {
      await setContactMessageStatus(m.id, m.status === 'new' ? 'handled' : 'new')
      reload()
    } catch (err) {
      setActionError(err.message)
    }
  }

  if (error) return <Alert>Impossible de charger les messages</Alert>

  return (
    <Panel>
      <ListToolbar actions={<FilterSelect label="Statut" value={status} onChange={setStatus} options={STATUS_OPTIONS} />}>
        <h2 className="inbox__title">
          Messages reçus {unread > 0 && <Badge tone="red">{unread} à traiter</Badge>}
        </h2>
      </ListToolbar>
      {actionError && (
        <div className="info-text">
          <Alert>{actionError}</Alert>
        </div>
      )}

      {!data ? (
        <p className="info-text">Chargement…</p>
      ) : messages.length === 0 ? (
        <p className="info-text">Aucun message</p>
      ) : (
        <ul className="inbox">
          {messages.map((m) => (
            <li key={m.id} className={`inbox__item${m.status === 'new' ? ' is-new' : ''}`}>
              <div className="inbox__head">
                <div>
                  <h3>{m.subject}</h3>
                  <p className="inbox__meta">
                    {m.sender_name}
                    {m.organization && ` · ${m.organization}`} · {dateTimeFormat.format(new Date(m.created_at))}
                  </p>
                </div>
                <Badge tone={STATUS[m.status].tone}>{STATUS[m.status].label}</Badge>
              </div>
              <p className="inbox__body">{m.body}</p>
              <div className="inbox__actions">
                <a className="btn btn--secondary" href={`mailto:${m.sender_email}?subject=${encodeURIComponent(`Re: ${m.subject}`)}`}>
                  Répondre ({m.sender_email})
                </a>
                <Button variant="secondary" icon={m.status === 'new' ? 'check' : 'clock'} onClick={() => toggle(m)}>
                  {m.status === 'new' ? 'Marquer comme traité' : 'Remettre à traiter'}
                </Button>
                <Button variant="ghost" icon="trash" aria-label={`Supprimer le message « ${m.subject} »`} onClick={() => setDeleting(m)} />
              </div>
            </li>
          ))}
        </ul>
      )}
      {data && <ListCount count={messages.length} singular="message" plural="messages" />}

      {deleting && (
        <ConfirmDialog
          title="Supprimer le message"
          onConfirm={() => deleteContactMessage(deleting.id)}
          onClose={() => setDeleting(null)}
          onDone={() => {
            setDeleting(null)
            reload()
          }}
        >
          Supprimer définitivement le message « {deleting.subject} » de {deleting.sender_name} ? Cette action est
          irréversible.
        </ConfirmDialog>
      )}
    </Panel>
  )
}
