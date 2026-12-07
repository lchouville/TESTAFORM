import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SessionFormDialog from './SessionFormDialog'

const api = vi.hoisted(() => ({
  createSession: vi.fn(async () => ({ id: 's1' })),
  setSessionGroups: vi.fn(async () => ({})),
}))
vi.mock('../api/sessions', () => ({
  ...api,
  updateSession: vi.fn(),
  fetchOrganizations: async () => [],
  fetchSession: async () => null,
  fetchSessionGroups: async () => [],
  fetchGroups: async () => [{ id: 'g1', name: '6e B', organization_id: 'o1', participants: 3 }],
}))
vi.mock('../api/tests', () => ({ fetchTests: async () => [] }))

beforeEach(() => {
  vi.clearAllMocks()
  HTMLDialogElement.prototype.showModal ??= function () { this.open = true } // absent de jsdom
  HTMLDialogElement.prototype.close ??= function () { this.open = false }
})

describe('SessionFormDialog groups', () => {
  it('offers the groups only for a group session and saves them with the session', async () => {
    render(<SessionFormDialog user={{ role: 'delegate_user' }} onClose={() => {}} onSaved={() => {}} />)
    expect(screen.queryByText(/Groupes de la session/)).toBeNull()

    fireEvent.change(screen.getByLabelText('Catégorie'), { target: { value: 'group' } })
    fireEvent.click(await screen.findByLabelText(/6e B/))
    fireEvent.change(screen.getByLabelText('Nom de la session'), { target: { value: 'Bilan' } })
    fireEvent.change(screen.getByLabelText('Date'), { target: { value: '2027-01-10' } })
    fireEvent.click(screen.getByRole('button', { name: 'Créer la session' }))

    await waitFor(() => expect(api.setSessionGroups).toHaveBeenCalledWith('s1', ['g1']))
  })

  it('does not touch groups for another category', async () => {
    render(<SessionFormDialog user={{ role: 'delegate_user' }} onClose={() => {}} onSaved={() => {}} />)
    fireEvent.change(screen.getByLabelText('Catégorie'), { target: { value: 'event' } })
    fireEvent.change(screen.getByLabelText('Nom de la session'), { target: { value: 'Open' } })
    fireEvent.change(screen.getByLabelText('Date'), { target: { value: '2027-01-10' } })
    fireEvent.click(screen.getByRole('button', { name: 'Créer la session' }))
    await waitFor(() => expect(api.createSession).toHaveBeenCalled())
    expect(api.setSessionGroups).not.toHaveBeenCalled()
  })
})
