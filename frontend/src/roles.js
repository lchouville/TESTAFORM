// Libellés et couleurs de badge par rôle (noms issus de la table `role`).
export const ROLES = {
  league_admin: { label: 'Administrateur', tone: 'grey' },
  delegate_user: { label: 'Délégué', tone: 'red' },
  accountant_reader: { label: 'Lecteur comptable', tone: 'blue' },
  participant: { label: 'Participant', tone: 'gold' },
}

export function roleLabel(role) {
  return ROLES[role]?.label ?? role
}
