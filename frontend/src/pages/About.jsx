import { useSiteSettings } from '../api/settings'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Panel, { PageHead } from '../components/Panel'
import { href } from '../router'
import './InfoPages.css'

const QUALITIES = ['Endurance', 'Force', 'Vitesse', 'Coordination', 'Souplesse', 'Équilibre']

// Présentation du dispositif, liens utiles et mentions légales (paramètres du site).
export default function About({ user, onLogout }) {
  const site = useSiteSettings()

  return (
    <AppShell user={user} current="about" onLogout={onLogout}>
      <PageHead title="À propos" subtitle="TESTAFORM® — Bougez Vous Avec Nous (BVAN)" />

      <Panel title="Le dispositif">
        <div className="info-text">
          <p>
            TESTAFORM® est un dispositif breveté par la Ligue de Normandie d’Athlétisme. Il évalue la condition
            physique de chacun grâce à une batterie de tests physiques adaptés à l’âge, puis oriente vers une pratique
            sportive adaptée.
          </p>
          <p>
            Il s’adresse aux écoles, associations, entreprises, collectivités, clubs et événements sportifs du
            territoire, dans une démarche de prévention santé : « améliorez votre santé par le mouvement ».
          </p>
        </div>
      </Panel>

      <Panel title="Comment ça marche">
        <ol className="info-steps">
          <li>
            <strong>Une session de tests</strong>
            Une structure partenaire organise une session (événement, groupe ou classe) et y inscrit ses participants.
          </li>
          <li>
            <strong>Des tests adaptés à l’âge</strong>
            Chaque participant passe les tests de sa tranche d’âge ; ses performances sont comparées aux barèmes de la
            Ligue.
          </li>
          <li>
            <strong>Un bilan et une orientation</strong>
            Il reçoit sa fiche de résultats, avec son niveau par qualité physique et des pistes pour progresser en
            club.
          </li>
        </ol>
      </Panel>

      <Panel title="Qualités physiques évaluées">
        <div className="info-tags">
          {QUALITIES.map((q) => (
            <Badge key={q} tone="navy">
              {q}
            </Badge>
          ))}
        </div>
      </Panel>

      {site?.club_finder_url && (
        <Panel title="Pratiquer l’athlétisme">
          <div className="info-text">
            <p>
              Envie de continuer ? Les clubs d’athlétisme normands accueillent tous les publics.{' '}
              <a href={site.club_finder_url} target="_blank" rel="noopener noreferrer">
                Trouver un club près de chez vous
              </a>
            </p>
          </div>
        </Panel>
      )}

      <Panel title="Mentions légales">
        <div className="info-text info-text--pre">
          {site?.legal_notice ? (
            <p>{site.legal_notice}</p>
          ) : (
            <p>Les mentions légales n’ont pas encore été renseignées.</p>
          )}
          <p>
            Pour toute question sur vos données, consultez la page <a href={href('contact')}>Contact</a>.
          </p>
        </div>
      </Panel>

      <Panel title="L’application">
        <div className="info-text">
          <p>
            Application réalisée pour la Ligue de Normandie d’Athlétisme par des apprenants de Zone01 Rouen, dans une
            démarche de numérique responsable : pages légères, aucune ressource tierce, polices et images hébergées
            sur le site.
          </p>
        </div>
      </Panel>
    </AppShell>
  )
}
