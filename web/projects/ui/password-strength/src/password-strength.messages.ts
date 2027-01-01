import { defineMessages } from '@corelog/core';

/** Level names by score, 0 (empty) to 4 (strong). The Spanish names match the core labels. */
export const PASSWORD_STRENGTH_MESSAGES = defineMessages(
  {
    levels: ['', 'Débil', 'Aceptable', 'Buena', 'Fuerte'],
    strength: (label: string) => 'Seguridad de la contraseña: ' + label,
  },
  {
    levels: ['', 'Weak', 'Fair', 'Good', 'Strong'],
    strength: (label: string) => 'Password strength: ' + label,
  },
);
