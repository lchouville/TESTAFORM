// Calcule les coordonnées SVG d'une courbe : x proportionnel à la date,
// y proportionnel à la valeur (haut = plus grand). Une valeur unique ou une
// série plate est centrée.
export function layoutPoints(points, { width, height, pad }) {
  const times = points.map((p) => Date.parse(p.date))
  const values = points.map((p) => p.value)
  const [t0, t1] = [Math.min(...times), Math.max(...times)]
  const [v0, v1] = [Math.min(...values), Math.max(...values)]
  const w = width - pad.left - pad.right
  const h = height - pad.top - pad.bottom
  return points.map((p, i) => ({
    ...p,
    x: t1 === t0 ? pad.left + w / 2 : pad.left + ((times[i] - t0) / (t1 - t0)) * w,
    y: v1 === v0 ? pad.top + h / 2 : pad.top + (1 - (values[i] - v0) / (v1 - v0)) * h,
  }))
}
