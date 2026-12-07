import { useState } from 'react'
import { formatDate, formatNumber } from '../labels'
import { layoutPoints } from './chartLayout'
import './LineChart.css'

const BOX = { width: 320, height: 150, pad: { left: 14, right: 14, top: 18, bottom: 24 } }

// Courbe d'évolution d'une série (une seule couleur : pas de légende, le
// titre nomme la série). Valeurs affichées au premier et au dernier point,
// infobulle au survol et au focus clavier, tableau équivalent sous la courbe.
export default function LineChart({ title, unit, points }) {
  const [active, setActive] = useState(null)
  const laid = layoutPoints(points, BOX)
  const path = laid.map((p, i) => `${i ? 'L' : 'M'}${p.x},${p.y}`).join(' ')
  const edges = new Set([0, laid.length - 1])
  const tip = active !== null ? laid[active] : null

  return (
    <figure className="line-chart">
      <figcaption>{title}</figcaption>
      <div className="line-chart__plot">
        <svg viewBox={`0 0 ${BOX.width} ${BOX.height}`} role="img" aria-label={`${title} : ${points.length} résultat${points.length > 1 ? 's' : ''}`}>
          <line className="line-chart__axis" x1={BOX.pad.left} x2={BOX.width - BOX.pad.right} y1={BOX.height - BOX.pad.bottom} y2={BOX.height - BOX.pad.bottom} />
          {laid.length > 1 && <path className="line-chart__line" d={path} />}
          {laid.map((p, i) => (
            <g key={p.date + i}>
              <circle
                className="line-chart__dot"
                cx={p.x} cy={p.y} r="5"
                tabIndex={0}
                aria-label={`${p.label} : ${formatNumber(p.value)} ${unit}`}
                onMouseEnter={() => setActive(i)}
                onMouseLeave={() => setActive(null)}
                onFocus={() => setActive(i)}
                onBlur={() => setActive(null)}
              />
              {edges.has(i) && (
                <text className="line-chart__value" x={p.x} y={p.y - 10} textAnchor={laid.length > 1 ? (i === 0 ? 'start' : 'end') : 'middle'}>
                  {formatNumber(p.value)}
                </text>
              )}
              {edges.has(i) && (
                <text className="line-chart__date" x={p.x} y={BOX.height - 6} textAnchor={laid.length > 1 ? (i === 0 ? 'start' : 'end') : 'middle'}>
                  {formatDate(p.date)}
                </text>
              )}
            </g>
          ))}
        </svg>
        {tip && (
          <div className="line-chart__tip" style={{ left: `${(tip.x / BOX.width) * 100}%`, top: `${(tip.y / BOX.height) * 100}%` }} role="status">
            <b>{formatNumber(tip.value)} {unit}</b>
            <span>{tip.label} · {formatDate(tip.date)}</span>
          </div>
        )}
      </div>
      <details className="line-chart__table">
        <summary>Voir en tableau</summary>
        <table>
          <thead><tr><th scope="col">Date</th><th scope="col">Session</th><th scope="col">Résultat ({unit})</th></tr></thead>
          <tbody>
            {points.map((p, i) => (
              <tr key={p.date + i}><td>{formatDate(p.date)}</td><td>{p.label}</td><td>{formatNumber(p.value)}</td></tr>
            ))}
          </tbody>
        </table>
      </details>
    </figure>
  )
}
