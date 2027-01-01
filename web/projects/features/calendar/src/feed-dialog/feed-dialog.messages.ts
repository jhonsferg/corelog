import { defineMessages } from '@corelog/core';

export const FEED_DIALOG_MESSAGES = defineMessages(
  {
    heading: 'Suscribirse al calendario (ICS)',
    subtitle: 'Mira tus eventos en Google Calendar, Outlook o Apple Calendar.',
    addressNote:
      'Copia esta dirección ahora y pégala en tu aplicación de calendario. ' +
      'Por seguridad no podrás volver a verla.',
    addressLabel: 'Dirección de la suscripción',
    copied: 'Copiado',
    copy: 'Copiar',
    enabledNote:
      'Tu suscripción está activa. La dirección solo se muestra al crearla; ' +
      'si la perdiste, crea una nueva (la anterior dejará de funcionar).',
    disabledNote:
      'Todavía no tienes una suscripción. ' +
      'Crea una dirección privada para ver tus eventos en otras aplicaciones.',
    revoke: 'Revocar',
    createNew: 'Crear una nueva dirección',
    create: 'Crear dirección',
  },
  {
    heading: 'Subscribe to the calendar (ICS)',
    subtitle: 'See your events in Google Calendar, Outlook or Apple Calendar.',
    addressNote:
      'Copy this address now and paste it into your calendar app. ' +
      'For security you will not be able to see it again.',
    addressLabel: 'Subscription address',
    copied: 'Copied',
    copy: 'Copy',
    enabledNote:
      'Your subscription is active. The address is only shown when it is created; ' +
      'if you lost it, create a new one (the previous one will stop working).',
    disabledNote:
      'You do not have a subscription yet. ' +
      'Create a private address to see your events in other apps.',
    revoke: 'Revoke',
    createNew: 'Create a new address',
    create: 'Create address',
  },
);
