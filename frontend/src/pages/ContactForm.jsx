import { useState } from 'react'
import { sendContactMessage } from '../api/contact'
import Alert from '../components/Alert'
import Button from '../components/Button'
import Panel from '../components/Panel'
import TextField, { TextAreaField } from '../components/TextField'

// Formulaire de contact : le nom et l'e-mail viennent du compte connecté,
// la Ligue peut donc toujours répondre.
export default function ContactForm({ user }) {
  const [error, setError] = useState(null)
  const [sending, setSending] = useState(false)
  const [sent, setSent] = useState(false)
  // Remonte le formulaire vide après un envoi réussi.
  const [formKey, setFormKey] = useState(0)

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    setError(null)
    setSent(false)
    setSending(true)
    try {
      await sendContactMessage({ subject: form.subject, body: form.body })
      setSent(true)
      setFormKey((k) => k + 1)
    } catch (err) {
      setError(err.message)
    } finally {
      setSending(false)
    }
  }

  return (
    <Panel title="Écrire à la Ligue">
      <form key={formKey} className="info-text contact-form" onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        {sent && <Alert tone="success">Message envoyé : la Ligue vous répondra à l’adresse {user.email}.</Alert>}
        <p className="contact-form__from">
          Envoyé en tant que{' '}
          <strong>
            {user.first_name} {user.last_name}
          </strong>{' '}
          ({user.email})
        </p>
        <TextField id="subject" label="Objet" maxLength={150} required />
        <TextAreaField id="body" label="Message" rows={6} maxLength={5000} required />
        <div className="contact-form__actions">
          <Button type="submit" icon="mail" disabled={sending}>
            {sending ? 'Envoi…' : 'Envoyer le message'}
          </Button>
        </div>
      </form>
    </Panel>
  )
}
