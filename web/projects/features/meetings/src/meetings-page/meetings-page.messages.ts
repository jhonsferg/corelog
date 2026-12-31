import { defineMessages } from '@corelog/core';

/** Texts of the meetings list screen. */
export const MEETINGS_PAGE_MESSAGES = defineMessages(
  {
    title: 'Reuniones',
    subtitle: 'Salas de video de tu organización, con enlace para compartir y sala de espera.',
    newMeeting: 'Nueva reunión',
    pickOrgTitle: 'Elige una organización',
    pickOrgDescription:
      'Las reuniones pertenecen a una organización. Selecciona una para ver sus salas.',
    failTitle: 'No se pudieron cargar las reuniones',
    emptyTitle: 'Aún no hay reuniones',
    emptyDescription:
      'Crea una sala instantánea, programada o permanente y comparte su enlace.',
    withPasscode: 'Con código',
    copyLink: 'Copiar enlace',
    enter: 'Entrar',
    created: 'Reunión creada. Ya puedes compartir el enlace.',
    copied: 'Enlace copiado.',
    copyFailed: 'No se pudo copiar el enlace. Cópialo desde la reunión.',
  },
  {
    title: 'Meetings',
    subtitle: 'Video rooms of your organization, with a link to share and a waiting room.',
    newMeeting: 'New meeting',
    pickOrgTitle: 'Choose an organization',
    pickOrgDescription: 'Meetings belong to an organization. Select one to see its rooms.',
    failTitle: 'The meetings could not be loaded',
    emptyTitle: 'There are no meetings yet',
    emptyDescription: 'Create an instant, scheduled or permanent room and share its link.',
    withPasscode: 'With passcode',
    copyLink: 'Copy link',
    enter: 'Join',
    created: 'Meeting created. You can share the link now.',
    copied: 'Link copied.',
    copyFailed: 'The link could not be copied. Copy it from the meeting.',
  },
);
