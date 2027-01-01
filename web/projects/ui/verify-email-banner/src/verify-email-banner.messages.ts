import { defineMessages } from '@corelog/core';

export const VERIFY_EMAIL_BANNER_MESSAGES = defineMessages(
  {
    label: 'Verificación del correo',
    closeLabel: 'Cerrar el aviso de verificación',
    title: 'Verifica tu correo',
    unconfirmed: 'Aún no confirmaste',
    restriction:
      'Hasta que lo confirmes no podrás recuperar tu contraseña ni recibir avisos por correo.',
    sending: 'Enviando...',
    resend: 'Reenviar correo',
    sentOk: 'Te enviamos un correo con el enlace. Revisa tu bandeja de entrada.',
    rateLimited:
      'Pediste demasiados correos seguidos. Espera un momento antes de volver a intentarlo.',
    unavailable: 'El envío de correos no está disponible por ahora. Inténtalo más tarde.',
    failed: 'No pudimos enviar el correo. Inténtalo de nuevo.',
  },
  {
    label: 'Email verification',
    closeLabel: 'Close the verification notice',
    title: 'Verify your email',
    unconfirmed: "You haven't confirmed",
    restriction:
      'Until you confirm it, you cannot recover your password or receive email notices.',
    sending: 'Sending...',
    resend: 'Resend email',
    sentOk: 'We sent you an email with the link. Check your inbox.',
    rateLimited: 'You requested too many emails in a row. Wait a moment before trying again.',
    unavailable: 'Sending emails is not available right now. Try again later.',
    failed: "We couldn't send the email. Try again.",
  },
);
