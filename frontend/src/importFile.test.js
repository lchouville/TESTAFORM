import { describe, expect, it } from 'vitest'
import { IMPORT_KINDS } from './importKinds'
import { mapTable, parseCsv, templateCsv } from './importFile'

describe('parseCsv', () => {
  it('détecte le point-virgule et enlève le BOM', () => {
    expect(parseCsv('﻿a;b\r\n1;2\r\n')).toEqual([['a', 'b'], ['1', '2']])
  })
  it('détecte la virgule et gère les guillemets', () => {
    expect(parseCsv('a,b\n"x, y","il dit ""oui"""')).toEqual([['a', 'b'], ['x, y', 'il dit "oui"']])
  })
  it('garde un saut de ligne entre guillemets', () => {
    expect(parseCsv('a;b\n"1\n2";3')).toEqual([['a', 'b'], ['1\n2', '3']])
  })
})

describe('mapTable', () => {
  it('reconnaît les colonnes du modèle', () => {
    const { rows, lines, missing, ignored } = mapTable(parseCsv(templateCsv()))
    expect(missing).toEqual([])
    expect(ignored).toEqual([])
    expect(lines).toEqual([2])
    expect(rows[0]).toMatchObject({ last_name: 'Dupont', first_name: 'Léa', height_cm: '152', group: '6e B', licensed: 'oui' })
  })

  it('accepte des synonymes sans accent ni casse, signale colonnes manquantes et ignorées', () => {
    const { rows, missing, ignored } = mapTable([
      ['NOM', 'prenom', 'Classe', 'Commentaire'],
      ['Martin', 'Paul', '5e A', 'x'],
    ])
    expect(rows[0]).toMatchObject({ last_name: 'Martin', first_name: 'Paul', group: '5e A', sex: '' })
    expect(missing).toEqual(['Date de naissance', 'Sexe', 'Taille (cm)', 'Poids (kg)'])
    expect(ignored).toEqual(['Commentaire'])
  })

  it('saute les lignes vides en gardant le vrai numéro de ligne', () => {
    const { lines } = mapTable([['Nom'], ['A'], ['', ''], ['B']])
    expect(lines).toEqual([2, 4])
  })
})

describe('import kinds', () => {
  it.each(Object.keys(IMPORT_KINDS))('the %s template maps back to its own columns, nothing missing nor ignored', (kind) => {
    const { columns, example } = IMPORT_KINDS[kind]
    const { rows, missing, ignored } = mapTable(parseCsv(templateCsv(columns, example)), columns)
    expect(missing).toEqual([])
    expect(ignored).toEqual([])
    expect(Object.keys(rows[0])).toEqual(columns.map((c) => c.key))
  })

  it('reads a file exported by the server (French headers) as is', () => {
    const { rows, missing } = mapTable(
      [
        ['Test', 'Sexe', "Tranche d'âge", 'Niveau', 'Seuil', 'Recommandations'],
        ['Course navette', 'M', '11-18', 'Bien', '12,5', 'Bravo'],
      ],
      IMPORT_KINDS.grids.columns,
    )
    expect(missing).toEqual([])
    expect(rows[0]).toEqual({ test: 'Course navette', sex: 'M', age_band: '11-18', level: 'Bien', threshold: '12,5', recommendations: 'Bravo' })
  })

  it('reports the missing required columns of the kind', () => {
    const { missing } = mapTable([['Nom']], IMPORT_KINDS.sessions.columns)
    expect(missing).toEqual(['Date', 'Catégorie'])
  })
})

