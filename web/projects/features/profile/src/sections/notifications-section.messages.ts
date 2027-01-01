import { defineMessages } from '@corelog/core';

export const NOTIFICATIONS_SECTION_MESSAGES = defineMessages(
  {
    title: 'Avisos',
    description:
      'Elige cómo quieres enterarte: en la campana de la barra superior, por correo o ambos.',
    inAppTitle: 'Avisos en la aplicación',
    inAppHint: 'Recibe un aviso cuando te asignen una incidencia o te mencionen.',
    loading: 'Cargando preferencias...',
    emailTitle: 'Correo',
    emailHint:
      'Inmediato envía un correo por cada aviso. ' +
      'El resumen diario reúne los avisos del día en un solo correo.',
    digestNote:
      'El resumen diario se envía a las 08:00 UTC (hora universal) y no se puede cambiar.',
    ownTitle: 'Notificarme de mis propias acciones',
    ownHint:
      'Por defecto no recibes avisos de lo que haces tú mismo. ' +
      'Actívalo si quieres verlos también.',
    modes: {
      immediate: 'Inmediato',
      daily: 'Resumen diario',
      off: 'Apagado',
    },
    inAppOn: 'Avisos en la aplicación activados',
    inAppOff: 'Avisos en la aplicación desactivados',
    emailSaved: 'Correo actualizado',
    ownOn: 'Recibirás avisos de tus propias acciones',
    ownOff: 'No recibirás avisos de tus propias acciones',
    saveFailed: 'No se pudo guardar la preferencia',
  },
  {
    title: 'Notifications',
    description:
      'Choose how you want to hear about things: in the bell at the top bar, by email or both.',
    inAppTitle: 'In-app notifications',
    inAppHint: 'Get a notice when an issue is assigned to you or you are mentioned.',
    loading: 'Loading preferences...',
    emailTitle: 'Email',
    emailHint:
      'Immediate sends one email for each notice. ' +
      'The daily summary gathers the day’s notices into one email.',
    digestNote: 'The daily summary is sent at 08:00 UTC (universal time) and cannot be changed.',
    ownTitle: 'Notify me about my own actions',
    ownHint:
      'By default you do not get notices about what you do yourself. ' +
      'Turn it on if you want to see them too.',
    modes: {
      immediate: 'Immediate',
      daily: 'Daily summary',
      off: 'Off',
    },
    inAppOn: 'In-app notifications turned on',
    inAppOff: 'In-app notifications turned off',
    emailSaved: 'Email updated',
    ownOn: 'You will get notices about your own actions',
    ownOff: 'You will not get notices about your own actions',
    saveFailed: 'The preference could not be saved',
  },
);
