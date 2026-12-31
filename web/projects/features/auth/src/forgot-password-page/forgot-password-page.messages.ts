import { defineMessages } from '@corelog/core';

export const FORGOT_PASSWORD_MESSAGES = defineMessages(
  {
    title: 'Recupera tu contraseña',
    subtitle: 'Te enviaremos un enlace para elegir una contraseña nueva.',
    switchText: '¿Ya la recordaste?',
    switchLabel: 'Iniciar sesión',
    sent:
      'Si el correo está registrado, recibirás un mensaje con las instrucciones. Revisa también la carpeta de correo no deseado.',
    resendIn: (seconds: number) => `Reenviar en ${seconds} s`,
    resend: 'Reenviar el correo',
    useAnotherEmail: 'Usar otro correo',
    backToSignIn: 'Volver al inicio de sesión',
    email: 'Correo electrónico',
    emailInvalid: 'Introduce un correo electrónico válido',
    waitSeconds: (seconds: number) => `Espera ${seconds} s`,
    sendLink: 'Enviar el enlace',
  },
  {
    title: 'Recover your password',
    subtitle: "We'll send you a link to choose a new password.",
    switchText: 'Remember it now?',
    switchLabel: 'Sign in',
    sent:
      'If the email is registered, you will receive a message with instructions. Check your spam folder too.',
    resendIn: (seconds: number) => `Resend in ${seconds} s`,
    resend: 'Resend the email',
    useAnotherEmail: 'Use another email',
    backToSignIn: 'Back to sign in',
    email: 'Email',
    emailInvalid: 'Enter a valid email address',
    waitSeconds: (seconds: number) => `Wait ${seconds} s`,
    sendLink: 'Send the link',
  },
);
