import { defineMessages } from '@corelog/core';

export const ORG_LOGO_FIELD_MESSAGES = defineMessages(
  {
    logoOf: (name: string) => `Logo de ${name}`,
    noLogo: 'Sin logo',
    hint: 'PNG, JPEG o WebP de hasta 2 MB.',
    upload: 'Subir logo',
    uploadDisabledHint: 'Solo propietarios y administradores pueden cambiar el logo.',
    remove: 'Quitar logo',
    chooseFile: 'Elegir archivo de logo',
    updated: 'Logo actualizado',
    uploadFallback: 'No se pudo subir el logo.',
    removed: 'Logo eliminado',
    removeFallback: 'No se pudo quitar el logo.',
  },
  {
    logoOf: (name: string) => `Logo of ${name}`,
    noLogo: 'No logo',
    hint: 'PNG, JPEG or WebP up to 2 MB.',
    upload: 'Upload logo',
    uploadDisabledHint: 'Only owners and administrators can change the logo.',
    remove: 'Remove logo',
    chooseFile: 'Choose a logo file',
    updated: 'Logo updated',
    uploadFallback: 'The logo could not be uploaded.',
    removed: 'Logo removed',
    removeFallback: 'The logo could not be removed.',
  },
);
