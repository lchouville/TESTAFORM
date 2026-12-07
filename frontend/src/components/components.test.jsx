import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Badge from './Badge'
import StatCard from './StatCard'

describe('Badge', () => {
  it('applique la teinte demandée, grise par défaut', () => {
    const { rerender } = render(<Badge tone="gold">En cours</Badge>)
    expect(screen.getByText('En cours')).toHaveClass('badge', 'badge--gold')
    rerender(<Badge>Neutre</Badge>)
    expect(screen.getByText('Neutre')).toHaveClass('badge--grey')
  })
})

describe('StatCard', () => {
  it('affiche le chiffre clé et son libellé', () => {
    render(<StatCard value={42} label="Participants" icon="users" tone="navy" />)
    expect(screen.getByText('42')).toBeInTheDocument()
    expect(screen.getByText('Participants')).toBeInTheDocument()
  })
})
