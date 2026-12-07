import { useSiteSettings } from '../api/settings'
import AppShell from '../components/AppShell'
import Icon from '../components/Icon'
import Panel, { PageHead } from '../components/Panel'
import { href } from '../router'
import ContactForm from './ContactForm'
import ContactInbox from './ContactInbox'
import './InfoPages.css'

// Coordonnées de la Ligue, renseignées par l'admin dans les paramètres.
export default function Contact({ user, onLogout }) {
  const site = useSiteSettings()
  const items = site
    ? [
        site.contact_email && {
          icon: 'mail',
          label: 'E-mail',
          value: <a href={`mailto:${site.contact_email}`}>{site.contact_email}</a>,
        },
        site.contact_phone && {
          icon: 'phone',
          label: 'Téléphone',
          value: <a href={`tel:${site.contact_phone.replace(/[^+\d]/g, '')}`}>{site.contact_phone}</a>,
        },
        site.contact_address && { icon: 'mapPin', label: 'Adresse', value: site.contact_address },
      ].filter(Boolean)
    : []

  return (
    <AppShell user={user} current="contact" onLogout={onLogout}>
      <PageHead title="Contact" subtitle="Ligue de Normandie d’Athlétisme — dispositif TESTAFORM® / BVAN" />

      <Panel title="Nous joindre">
        {!site ? (
          <p className="info-text">Chargement…</p>
        ) : items.length === 0 ? (
          <p className="info-text">
            Les coordonnées de contact n’ont pas encore été renseignées
            {user.role === 'league_admin' && (
              <>
                {' '}
                : ajoutez-les dans les <a href={href('settings')}>paramètres</a>
              </>
            )}
            .
          </p>
        ) : (
          <dl className="contact-list">
            {items.map((item) => (
              <div key={item.label} className="contact-item">
                <Icon name={item.icon} />
                <div>
                  <dt>{item.label}</dt>
                  <dd>{item.value}</dd>
                </div>
              </div>
            ))}
          </dl>
        )}
      </Panel>

      {user.role === 'league_admin' ? <ContactInbox /> : <ContactForm user={user} />}

      <Panel title="Vos données personnelles">
        <div className="info-text">
          <p>
            Vous pouvez demander l’accès, la rectification ou la suppression des données d’un participant en écrivant
            à la Ligue{site?.contact_email ? ' à l’adresse ci-dessus' : ''}. Les conditions sont précisées dans les{' '}
            <a href={href('about')}>mentions légales</a>.
          </p>
        </div>
      </Panel>
    </AppShell>
  )
}
