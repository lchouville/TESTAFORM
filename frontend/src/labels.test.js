import { describe, expect, it } from 'vitest'
import { ageBandOptions, formatDate, formatNumber, matchesWords, parsePerformance, qualityTone, unitLabel } from './labels'
import { roleLabel } from './roles'

describe('labels', () => {
  it('formatDate ne décale pas la date selon le fuseau', () => {
    expect(formatDate('2026-09-12')).toMatch(/^12 sept\.? 2026$/)
    expect(formatDate('2026-01-01')).toMatch(/^1(er)? janv\.? 2026$/)
  })

  it('formatNumber enlève les zéros inutiles, virgule française', () => {
    expect(formatNumber('15.00')).toBe('15')
    expect(formatNumber(5.3)).toBe('5,3')
    expect(formatNumber(1240)).toMatch(/^1\s?240$/)
  })

  it("ageBandOptions dédoublonne et trie par âge (pas par ordre alphabétique)", () => {
    expect(ageBandOptions(['65+', '11-18', '6-10', '11-18', '19-39'])).toEqual([
      { value: '6-10', label: '6-10 ans' },
      { value: '11-18', label: '11-18 ans' },
      { value: '19-39', label: '19-39 ans' },
      { value: '65+', label: '65+ ans' },
    ])
  })

  it('unitLabel et qualityTone ont une valeur de repli', () => {
    expect(unitLabel('sec')).toBe('Secondes')
    expect(unitLabel('parsec')).toBe('parsec')
    expect(qualityTone('Force')).toBe('red')
    expect(qualityTone('Inconnue')).toBe('grey')
  })

  it('roleLabel traduit les rôles et renvoie le nom brut sinon', () => {
    expect(roleLabel('league_admin')).toBe('Administrateur')
    expect(roleLabel('accountant_reader')).toBe('Lecteur comptable')
    expect(roleLabel('autre')).toBe('autre')
  })
})

describe('matchesWords', () => {
  it('cherche au début des mots du prénom ou du nom', () => {
    expect(matchesWords('th', 'Thomas', 'Martin')).toBe(true)
    expect(matchesWords('th', 'Nathan', 'Dupont')).toBe(false)
    expect(matchesWords('mar', 'Thomas', 'Martin')).toBe(true)
  })
  it('ignore casse et accents, et combine plusieurs mots', () => {
    expect(matchesWords('LEA du', 'Léa', 'Dupont')).toBe(true)
    expect(matchesWords('lea mar', 'Léa', 'Dupont')).toBe(false)
    expect(matchesWords('', 'Léa', 'Dupont')).toBe(true)
  })
  it('lit les noms composés comme plusieurs mots', () => {
    expect(matchesWords('pierre', 'Jean-Pierre', 'Durand')).toBe(true)
  })
})

describe('matchesWords (ponctuation)', () => {
  it('traite apostrophes, points et tirets comme des espaces', () => {
    expect(matchesWords('hiver', 'Bilan de mi-saison — hiver')).toBe(true)
    expect(matchesWords('saison', 'Bilan de mi-saison')).toBe(true)
    expect(matchesWords('aison', 'Bilan de mi-saison')).toBe(false)
    expect(matchesWords("d'a", "Classe d'Alice")).toBe(true)
    expect(matchesWords('mi-sa', 'Bilan de mi-saison')).toBe(true)
  })
})

describe('parsePerformance', () => {
  it('accepte virgule et point, vide = null, le reste est invalide', () => {
    expect(parsePerformance(' 12,5 ')).toBe(12.5)
    expect(parsePerformance('1240')).toBe(1240)
    expect(parsePerformance('')).toBeNull()
    expect(parsePerformance('abc')).toBeNaN()
    expect(parsePerformance('-3')).toBeNaN()
    expect(parsePerformance('1,2,3')).toBeNaN()
  })
})
