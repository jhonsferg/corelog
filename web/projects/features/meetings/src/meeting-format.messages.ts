import { defineMessages } from '@corelog/core';

/** Texts the meeting helpers build: labels of rooms, roles and tracks, and the call errors. */
export const MEETING_FORMAT_MESSAGES = defineMessages(
  {
    mediaUnavailable:
      'Las videollamadas no están disponibles en este servidor en este momento. Pide a un administrador que configure el servicio de video.',
    fallbackError: 'No se pudo completar la acción. Inténtalo de nuevo.',
    kinds: { instant: 'Instantánea', scheduled: 'Programada', persistent: 'Permanente' },
    statuses: { open: 'Abierta', locked: 'Bloqueada', ended: 'Finalizada', expired: 'Caducada' },
    roles: { host: 'Anfitrión', cohost: 'Coanfitrión', member: 'Miembro', guest: 'Invitado' },
    tracks: {
      camera: 'Silenciar cámara',
      microphone: 'Silenciar micrófono',
      screen_share: 'Detener pantalla compartida',
      screen_share_audio: 'Silenciar audio de la pantalla',
    },
    persistentRoom: 'Sala fija',
    startsAt: (formatted: string) => `Inicio: ${formatted}`,
    noStartDate: 'Sin fecha de inicio',
  },
  {
    mediaUnavailable:
      'Video calls are not available on this server right now. Ask an administrator to set up the video service.',
    fallbackError: 'The action could not be completed. Try again.',
    kinds: { instant: 'Instant', scheduled: 'Scheduled', persistent: 'Permanent' },
    statuses: { open: 'Open', locked: 'Locked', ended: 'Ended', expired: 'Expired' },
    roles: { host: 'Host', cohost: 'Co-host', member: 'Member', guest: 'Guest' },
    tracks: {
      camera: 'Mute camera',
      microphone: 'Mute microphone',
      screen_share: 'Stop screen sharing',
      screen_share_audio: 'Mute screen audio',
    },
    persistentRoom: 'Permanent room',
    startsAt: (formatted: string) => `Starts: ${formatted}`,
    noStartDate: 'No start date',
  },
);
