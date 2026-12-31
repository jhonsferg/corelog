import { defineMessages } from '@corelog/core';

/**
 * Texts of the sign-in and sign-up failures that the auth screens write themselves. The Spanish
 * copy of the rate limit and of the network, permission and not-found failures comes from the core
 * helpers, so only the English side of those is kept here.
 */
export const AUTH_ERROR_MESSAGES = defineMessages(
  {
    fallbackLogin: 'No se pudo iniciar sesión. Revisa tus datos e inténtalo de nuevo.',
    fallbackRegister: 'No se pudo crear la cuenta. Inténtalo de nuevo en unos minutos.',
    badCredentials:
      'El correo o la contraseña no son correctos. Revísalos e inténtalo de nuevo.',
    codeInvalid: 'El código no es válido o ya se usó. Revísalo e inténtalo de nuevo.',
    challengeExpired: 'La verificación caducó. Inicia sesión de nuevo.',
    emailTaken: 'Ya existe una cuenta con este correo. Inicia sesión o usa otro correo.',
    accountDisabled:
      'Tu cuenta está desactivada. Pide a un administrador de tu organización que la reactive.',
    weakPassword: 'La contraseña es demasiado débil. Usa al menos 8 caracteres.',
    network: 'No se pudo conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.',
    forbidden:
      'No tienes permiso para hacer esto. Pide acceso a quien administra la organización.',
    notFound: 'No encontramos lo que buscas. Puede que se haya movido o eliminado.',
    emailNotVerified:
      'Tu correo todavía no está verificado. Abre el enlace del mensaje que te enviamos y vuelve a iniciar sesión.',
  },
  {
    fallbackLogin: 'Could not sign in. Check your details and try again.',
    fallbackRegister: 'Could not create the account. Try again in a few minutes.',
    badCredentials: 'The email or password is not correct. Check them and try again.',
    codeInvalid: 'The code is not valid or was already used. Check it and try again.',
    challengeExpired: 'The verification expired. Sign in again.',
    emailTaken: 'An account with this email already exists. Sign in or use another email.',
    accountDisabled:
      'Your account is disabled. Ask an administrator of your organization to reactivate it.',
    weakPassword: 'The password is too weak. Use at least 8 characters.',
    network: 'Could not connect to the server. Check your connection and try again.',
    forbidden:
      'You do not have permission to do this. Ask whoever manages the organization for access.',
    notFound: 'We could not find what you are looking for. It may have been moved or deleted.',
    emailNotVerified:
      'Your email is not verified yet. Open the link in the message we sent you and sign in again.',
  },
);

/** The wait of a rate limit written in English: "1 minute", "45 seconds", "2 hours". */
export function englishWait(seconds: number): string {
  const total = Math.max(1, Math.ceil(seconds));
  if (total < 60) return total === 1 ? '1 second' : `${total} seconds`;
  const minutes = Math.ceil(total / 60);
  if (minutes < 60) return minutes === 1 ? '1 minute' : `${minutes} minutes`;
  const hours = Math.ceil(minutes / 60);
  return hours === 1 ? '1 hour' : `${hours} hours`;
}
