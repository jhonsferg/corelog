import type { OrgRole } from '../models/organization.model';
import type { PeopleMember } from '../models/people.model';
import { defineMessages } from '../i18n/language.service';

/** Visual tone of a role badge. Mapped to the badge component by the feature that renders it. */
export type OrgRoleTone = 'info' | 'success' | 'neutral' | 'warning';

export const ORG_ROLE_LABEL_MESSAGES = defineMessages<Readonly<Record<OrgRole, string>>>(
  {
    owner: 'Propietario',
    admin: 'Administrador',
    member: 'Miembro',
    guest: 'Invitado',
  },
  {
    owner: 'Owner',
    admin: 'Administrator',
    member: 'Member',
    guest: 'Guest',
  },
);

/** Spanish role labels, kept for callers that render outside a language context. */
export const ORG_ROLE_LABELS: Readonly<Record<OrgRole, string>> = ORG_ROLE_LABEL_MESSAGES.es;

export const ORG_ROLE_TONES: Readonly<Record<OrgRole, OrgRoleTone>> = {
  owner: 'info',
  admin: 'success',
  member: 'neutral',
  guest: 'warning',
};

/** Case-insensitive match against name and email. An empty query keeps every member. */
export function filterMembers(members: readonly PeopleMember[], query: string): PeopleMember[] {
  const needle = query.trim().toLocaleLowerCase();
  if (!needle) return [...members];
  return members.filter(
    (member) =>
      member.name.toLocaleLowerCase().includes(needle) ||
      member.email.toLocaleLowerCase().includes(needle),
  );
}
