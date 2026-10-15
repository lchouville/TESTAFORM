import { useState } from 'react'
import { fetchSettings, updateSettings } from '../api/settings'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Button from '../components/Button'
import Panel, { PageHead } from '../components/Panel'
import { FieldRow } from '../components/Dialog'
import TextField, { TextAreaField } from '../components/TextField'
import { getTheme, setTheme, THEMES } from '../theme'
import './Settings.css'

const dateTimeFormat = new Intl.DateTimeFormat('fr-FR', { dateStyle: 'long', timeStyle: 'short' })

export default function Settings({ user, onLogout }) {
  return (
    <AppShell user={user} current="settings" onLogout={onLogout}>
      <PageHead
        title="Paramètres"
        subtitle={
          user.role === 'league_admin'
            ? 'Apparence de l’application sur cet appareil et paramètres généraux du site'
            : 'Apparence de l’application sur cet appareil'
        }
      />
      <Appearance />
      {user.role === 'league_admin' && <SiteSettings />}
    </AppShell>
  )
}

// Thème : préférence de l'appareil, appliquée immédiatement.
function Appearance() {
  const [theme, setCurrent] = useState(getTheme)

  function choose(value) {
    setTheme(value)
    setCurrent(value)
  }

  return (
    <Panel title="Apparence">
      <fieldset className="settings__body theme-choice">
        <legend>Thème</legend>
        {THEMES.map((t) => (
          <label key={t.value} className="theme-choice__option">
            <input type="radio" name="theme" value={t.value} checked={theme === t.value} onChange={() => choose(t.value)} />
            <span className={`theme-choice__preview theme-choice__preview--${t.value}`} aria-hidden="true" />
            <span>
              <span className="theme-choice__label">{t.label}</span>
              {t.hint && <span className="theme-choice__hint">{t.hint}</span>}
            </span>
          </label>
        ))}
      </fieldset>
    </Panel>
  )
}

// Paramètres généraux du site (admin Ligue), enregistrés ensemble.
function SiteSettings() {
  const { data, error: loadError, reload } = useApi(fetchSettings)
  const [error, setError] = useState(null)
  const [fieldErrors, setFieldErrors] = useState({})
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    const values = Object.fromEntries(new FormData(event.currentTarget))
    setError(null)
    setFieldErrors({})
    setSaved(false)
    setSaving(true)
    try {
      await updateSettings(values)
      setSaved(true)
      reload()
    } catch (err) {
      setError(err.message)
      setFieldErrors(err.fields)
    } finally {
      setSaving(false)
    }
  }

  if (loadError) return <Alert>Impossible de charger les paramètres du site</Alert>

  const v = data?.values
  return (
    <Panel title="Site">
      {!data ? (
        <p className="settings__body">Chargement…</p>
      ) : (
        // key : les champs non contrôlés relisent leurs valeurs après un enregistrement
        <form key={data.updated_at} className="settings__body" onSubmit={handleSubmit} noValidate>
          {error && <Alert>{error}</Alert>}
          {saved && <Alert tone="success">Paramètres enregistrés</Alert>}

          <h3 className="settings__section">Contact</h3>
          <p className="settings__help">Affiché sur la page Contact et en pied de page.</p>
          <FieldRow>
            <TextField
              id="contact_email"
              label="E-mail (facultatif)"
              icon="mail"
              type="email"
              defaultValue={v.contact_email}
              error={fieldErrors.contact_email}
            />
            <TextField
              id="contact_phone"
              label="Téléphone (facultatif)"
              type="tel"
              maxLength={30}
              defaultValue={v.contact_phone}
              error={fieldErrors.contact_phone}
            />
          </FieldRow>
          <TextAreaField
            id="contact_address"
            label="Adresse postale (facultatif)"
            rows={3}
            maxLength={300}
            defaultValue={v.contact_address}
            error={fieldErrors.contact_address}
          />

          <h3 className="settings__section">Liens</h3>
          <TextField
            id="site_url"
            label="Adresse du site"
            type="url"
            defaultValue={v.site_url}
            hint="Utilisée dans les liens et QR codes envoyés aux participants"
            error={fieldErrors.site_url}
            required
          />
          <TextField
            id="club_finder_url"
            label="Lien « Trouver un club » (facultatif)"
            type="url"
            defaultValue={v.club_finder_url}
            hint="Proposé sur la page À propos et les fiches de résultat pour orienter vers un club"
            error={fieldErrors.club_finder_url}
          />

          <h3 className="settings__section">Textes</h3>
          <TextField
            id="footer_mention"
            label="Mention de pied de page"
            maxLength={300}
            defaultValue={v.footer_mention}
            error={fieldErrors.footer_mention}
          />
          <TextAreaField
            id="legal_notice"
            label="Mentions légales et RGPD (facultatif)"
            rows={5}
            maxLength={5000}
            defaultValue={v.legal_notice}
            hint="Affichées sur la page À propos et reprises sur les fiches de résultat : responsable du traitement, droits d’accès et de rectification…"
            error={fieldErrors.legal_notice}
          />

          <h3 className="settings__section">Données</h3>
          <FieldRow>
            <TextField
              id="season_start"
              label="Début de saison (MM-JJ)"
              placeholder="09-01"
              pattern="\d{2}-\d{2}"
              maxLength={5}
              defaultValue={v.season_start}
              hint="Les statistiques par saison partent de cette date (01/09 par défaut)"
              error={fieldErrors.season_start}
              required
            />
            <TextField
              id="data_retention_months"
              label="Conservation des données (mois, facultatif)"
              type="number"
              min={1}
              max={240}
              defaultValue={v.data_retention_months}
              hint="Durée de conservation des données des participants, à fixer avec la Ligue"
              error={fieldErrors.data_retention_months}
            />
          </FieldRow>

          <div className="settings__footer">
            <p className="settings__meta">
              {data.updated_at &&
                `Dernière modification le ${dateTimeFormat.format(new Date(data.updated_at))}${
                  data.updated_by ? ` par ${data.updated_by}` : ''
                }`}
            </p>
            <Button type="submit" icon="check" disabled={saving}>
              {saving ? 'Enregistrement…' : 'Enregistrer'}
            </Button>
          </div>
        </form>
      )}
    </Panel>
  )
}
