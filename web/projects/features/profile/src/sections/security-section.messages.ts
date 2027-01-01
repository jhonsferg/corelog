import { defineMessages } from '@corelog/core';

export const SECURITY_SECTION_MESSAGES = defineMessages(
  {
    passwordTitle: 'Contraseña',
    passwordDescription:
      'Cámbiala si crees que otra persona la conoce. Las demás sesiones seguirán abiertas.',
    sessionsTitle: 'Sesiones y accesos',
    sessionsDescription: 'Dispositivos donde tu cuenta tiene la sesión abierta.',
    closeOthers: 'Cerrar las demás sesiones',
    othersTitle: '¿Cerrar las demás sesiones?',
    othersDescription: 'Tendrás que volver a iniciar sesión en esos dispositivos.',
    othersConfirm: 'Sí, cerrar',
    othersCancel: 'No',
    thisSession: 'Esta sesión',
    started: 'Iniciada',
    lastActivity: 'Última actividad',
    dateTimePattern: 'dd/MM/yyyy HH:mm',
    close: 'Cerrar',
    closeSession: (agent: string) => `Cerrar la sesión de ${agent}`,
    showMore: (count: number) =>
      count === 1 ? 'Mostrar 1 sesión más' : `Mostrar ${count} sesiones más`,
    dangerTitle: 'Zona de peligro',
    dangerDescription: 'Acciones que no se pueden deshacer.',
    deleteAccountLabel: 'Eliminar mi cuenta',
    deleteAccountHint:
      'Tu cuenta quedará desactivada y no podrás volver a entrar. ' +
      'Tus incidencias se conservan con tu nombre de solicitante.',
    deleteAccount: 'Eliminar cuenta',
    deleteDialogText:
      'Se cerrarán todas tus sesiones. Para confirmar, escribe tu contraseña actual.',
    currentPassword: 'Contraseña actual',
    cancel: 'Cancelar',
    passwordChanged: 'Contraseña cambiada',
    passwordFailed: 'No se pudo cambiar la contraseña',
    sessionClosed: 'Sesión cerrada',
    sessionFailed: 'No se pudo cerrar la sesión',
    othersClosed: 'Las demás sesiones se cerraron',
    othersFailed: 'No se pudieron cerrar las sesiones',
    sessionsFailed: 'No se pudieron cargar las sesiones',
    deactivated: 'Tu cuenta fue desactivada',
    deactivateFailed: 'No se pudo desactivar la cuenta',
    passwordlessHint:
      'Tu cuenta entra con un proveedor y todavía no tiene contraseña. Puedes crear una desde "¿Olvidaste tu contraseña?".',
    passwordlessNoReset: 'Tu cuenta entra con un proveedor y todavía no tiene contraseña.',
    setPassword: 'Crear contraseña',
    deleteDialogPasswordless:
      'Se cerrarán todas tus sesiones. Como entras con un proveedor, confirma con una sesión iniciada hace poco.',
    reauthRequired: 'Inicia sesión de nuevo y vuelve a intentarlo para confirmar que eres tú.',
  },
  {
    passwordTitle: 'Password',
    passwordDescription:
      'Change it if you think someone else knows it. The other sessions will stay open.',
    sessionsTitle: 'Sessions and access',
    sessionsDescription: 'Devices where your account has an open session.',
    closeOthers: 'Close the other sessions',
    othersTitle: 'Close the other sessions?',
    othersDescription: 'You will have to sign in again on those devices.',
    othersConfirm: 'Yes, close',
    othersCancel: 'No',
    thisSession: 'This session',
    started: 'Started',
    lastActivity: 'Last activity',
    dateTimePattern: 'MM/dd/yyyy HH:mm',
    close: 'Close',
    closeSession: (agent: string) => `Close the session of ${agent}`,
    showMore: (count: number) =>
      count === 1 ? 'Show 1 more session' : `Show ${count} more sessions`,
    dangerTitle: 'Danger zone',
    dangerDescription: 'Actions that cannot be undone.',
    deleteAccountLabel: 'Delete my account',
    deleteAccountHint:
      'Your account will be deactivated and you will not be able to sign in again. ' +
      'Your issues are kept with your name as requester.',
    deleteAccount: 'Delete account',
    deleteDialogText: 'All your sessions will be closed. To confirm, type your current password.',
    currentPassword: 'Current password',
    cancel: 'Cancel',
    passwordChanged: 'Password changed',
    passwordFailed: 'The password could not be changed',
    sessionClosed: 'Session closed',
    sessionFailed: 'The session could not be closed',
    othersClosed: 'The other sessions were closed',
    othersFailed: 'The other sessions could not be closed',
    sessionsFailed: 'The sessions could not be loaded',
    deactivated: 'Your account was deactivated',
    deactivateFailed: 'The account could not be deactivated',
    passwordlessHint:
      'Your account signs in with a provider and has no password yet. You can create one from "Forgot your password?".',
    passwordlessNoReset: 'Your account signs in with a provider and has no password yet.',
    setPassword: 'Create password',
    deleteDialogPasswordless:
      'All your sessions will be closed. As you sign in with a provider, confirm with a session opened recently.',
    reauthRequired: 'Sign in again and retry to confirm that it is you.',
  },
);
