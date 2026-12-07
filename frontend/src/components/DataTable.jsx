import './DataTable.css'

// Tableau générique : columns = [{ key, label, render? }], rows = objets.
// Défile horizontalement sur petit écran au lieu d'écraser les colonnes.
export default function DataTable({ columns, rows, rowKey, empty = 'Aucune donnée' }) {
  return (
    <div className="table-scroll" tabIndex={0} role="region" aria-label="Tableau, défilement horizontal possible">
      <table className="data-table">
        <thead>
          <tr>
            {columns.map((c) => (
              <th key={c.key} scope="col">{c.label}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <tr>
              <td colSpan={columns.length} className="data-table__empty">{empty}</td>
            </tr>
          ) : (
            rows.map((row) => (
              <tr key={rowKey(row)}>
                {columns.map((c) => (
                  <td key={c.key}>{c.render ? c.render(row) : row[c.key]}</td>
                ))}
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  )
}

// Cellule « nom en gras + sous-ligne » (nom / e-mail, session / date…).
export function CellTitle({ title, sub }) {
  return (
    <>
      <span className="data-table__title">{title}</span>
      {sub && <span className="data-table__sub">{sub}</span>}
    </>
  )
}
