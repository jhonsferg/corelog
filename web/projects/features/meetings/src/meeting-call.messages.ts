import { defineMessages } from '@corelog/core';

/** Texts of the media call: device and connection problems, shown while the call is open. */
export const MEETING_CALL_MESSAGES = defineMessages(
  {
    mic: 'No pudimos activar el micrófono. Revisa los permisos del navegador.',
    camera: 'No pudimos activar la cámara. Revisa los permisos del navegador.',
    screen: 'No se pudo compartir la pantalla.',
    connect: 'No pudimos conectar con la sala de video. Revisa tu conexión e inténtalo de nuevo.',
  },
  {
    mic: 'We could not turn on the microphone. Check the browser permissions.',
    camera: 'We could not turn on the camera. Check the browser permissions.',
    screen: 'The screen could not be shared.',
    connect: 'We could not connect to the video room. Check your connection and try again.',
  },
);
