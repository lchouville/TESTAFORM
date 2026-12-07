import { EXPORTS_AVAILABLE, listExportUrl } from '../api/sessions'
import Icon from './Icon'

// Liens « Excel » / « CSV » d'une liste (kind : participants, sessions, tests ou grids) ;
// absents de la démo, qui n'a pas de serveur pour produire les fichiers.
export default function DownloadLinks({ kind, noun, label = '' }) {
  if (!EXPORTS_AVAILABLE) return null
  return (
    <>
      {['xlsx', 'csv'].map((ext) => (
        <a key={ext} className="btn btn--secondary" href={listExportUrl(kind, ext)} download aria-label={`Exporter ${noun} en ${ext === 'xlsx' ? 'Excel' : 'CSV'}`}>
          <Icon name="download" />
          {label && `${label} `}
          {ext === 'xlsx' ? 'Excel' : 'CSV'}
        </a>
      ))}
    </>
  )
}
