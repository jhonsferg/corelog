import { defineMessages } from '@corelog/core';

export const PASSWORD_FORM_MESSAGES = defineMessages(
  {
    formLabel: 'Cambiar contraseña',
    currentLabel: 'Contraseña actual',
    currentRequired: 'La contraseña actual es obligatoria',
    newLabel: 'Nueva contraseña',
    newHelper: 'Usa al menos 8 caracteres.',
    newMinimum: 'La nueva contraseña debe tener al menos 8 caracteres',
    confirmLabel: 'Confirmar nueva contraseña',
    confirmRequired: 'Confirma la nueva contraseña',
    mismatch: 'Las contraseñas no coinciden',
  },
  {
    formLabel: 'Change password',
    currentLabel: 'Current password',
    currentRequired: 'The current password is required',
    newLabel: 'New password',
    newHelper: 'Use at least 8 characters.',
    newMinimum: 'The new password must have at least 8 characters',
    confirmLabel: 'Confirm new password',
    confirmRequired: 'Confirm the new password',
    mismatch: 'The passwords do not match',
  },
);
