import { describe, expect, it } from 'vitest'
import { layoutPoints } from './chartLayout'

const box = { width: 300, height: 100, pad: { left: 10, right: 10, top: 10, bottom: 10 } }

describe('layoutPoints', () => {
  it('places points by date and value, higher values higher on screen', () => {
    const pts = layoutPoints(
      [{ date: '2026-01-01', value: 10 }, { date: '2026-01-11', value: 20 }, { date: '2026-01-21', value: 30 }],
      box,
    )
    expect(pts.map((p) => p.x)).toEqual([10, 150, 290])
    expect(pts[0].y).toBe(90)
    expect(pts[2].y).toBe(10)
  })

  it('centres a single point and survives equal values', () => {
    const [p] = layoutPoints([{ date: '2026-01-01', value: 5 }], box)
    expect(p.x).toBe(150)
    expect(Number.isFinite(p.y)).toBe(true)
    const flat = layoutPoints([{ date: '2026-01-01', value: 5 }, { date: '2026-02-01', value: 5 }], box)
    expect(flat[0].y).toBe(flat[1].y)
  })
})
