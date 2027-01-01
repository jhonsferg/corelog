import { defineMessages } from '@corelog/core';

/** Texts shared by the team screens: membership errors and the member count. */
export const TEAM_COMMON_MESSAGES = defineMessages(
  {
    memberExists: 'Esa persona ya es miembro del equipo.',
    userNotInOrg: 'Esa persona no pertenece a la organización.',
    memberForbidden: 'No tienes permiso para gestionar los miembros de este equipo.',
    memberCount: (count: number) => (count === 1 ? '1 miembro' : `${count} miembros`),
  },
  {
    memberExists: 'That person is already a member of the team.',
    userNotInOrg: 'That person does not belong to the organization.',
    memberForbidden: 'You do not have permission to manage the members of this team.',
    memberCount: (count: number) => (count === 1 ? '1 member' : `${count} members`),
  },
);

export type TeamCommonTexts = (typeof TEAM_COMMON_MESSAGES)['es'];
