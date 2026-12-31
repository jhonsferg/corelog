import { defineMessages } from '@corelog/core';

export const RESET_PASSWORD_MESSAGES = defineMessages(
  {
    titleDone: 'Contraseña actualizada',
    titleInvalid: 'El enlace no es válido',
    titleForm: 'Elige una contraseña nueva',
    formSubtitle: 'Usa una contraseña que no hayas usado en otros sitios.',
    done:
      'Cambiaste tu contraseña. Por seguridad, cerramos tus sesiones abiertas: inicia sesión de nuevo.',
    signIn: 'Iniciar sesión',
    invalid:
      'Este enlace ya se usó, caducó o no es correcto. Pide uno nuevo para cambiar tu contraseña.',
    askNewLink: 'Pedir un enlace nuevo',
    backToSignIn: 'Volver al inicio de sesión',
    newPassword: 'Contraseña nueva',
    passwordHelper: 'Mínimo 10 caracteres combinando mayúsculas, minúsculas, números o símbolos.',
    confirmPassword: 'Confirmar contraseña',
    change: 'Cambiar contraseña',
    passwordRequired: 'Escribe la contraseña nueva',
    passwordMin: 'La contraseña debe tener al menos 10 caracteres',
    confirmRequired: 'Confirma tu contraseña',
    mismatch: 'Las contraseñas no coinciden',
    weak:
      'La contraseña es demasiado débil. Usa al menos 10 caracteres combinando mayúsculas, minúsculas, números o símbolos.',
    failed: 'No se pudo cambiar la contraseña. Inténtalo de nuevo en unos minutos.',
  },
  {
    titleDone: 'Password updated',
    titleInvalid: 'This link is not valid',
    titleForm: 'Choose a new password',
    formSubtitle: 'Use a password you have not used on other sites.',
    done:
      'You changed your password. For security, we closed your open sessions: sign in again.',
    signIn: 'Sign in',
    invalid:
      'This link was already used, has expired or is not correct. Ask for a new one to change your password.',
    askNewLink: 'Ask for a new link',
    backToSignIn: 'Back to sign in',
    newPassword: 'New password',
    passwordHelper: 'At least 10 characters mixing uppercase, lowercase, numbers or symbols.',
    confirmPassword: 'Confirm password',
    change: 'Change password',
    passwordRequired: 'Write the new password',
    passwordMin: 'The password must have at least 10 characters',
    confirmRequired: 'Confirm your password',
    mismatch: 'The passwords do not match',
    weak:
      'The password is too weak. Use at least 10 characters mixing uppercase, lowercase, numbers or symbols.',
    failed: 'The password could not be changed. Try again in a few minutes.',
  },
);
