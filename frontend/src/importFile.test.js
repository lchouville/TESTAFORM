import { describe, expect, it } from 'vitest'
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
