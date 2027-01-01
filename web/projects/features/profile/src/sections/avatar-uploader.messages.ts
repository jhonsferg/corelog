import { defineMessages } from '@corelog/core';

export const AVATAR_UPLOADER_MESSAGES = defineMessages(
  {
    preview: 'Vista previa',
    chooseFile: 'Elegir foto de perfil',
    save: 'Guardar foto',
    cancel: 'Cancelar',
    upload: 'Subir foto',
    remove: 'Quitar foto',
    hint: (maxMb: number) => `PNG, JPEG o WebP de hasta ${maxMb} MB.`,
    uploaded: 'Foto de perfil actualizada',
    removed: 'Foto de perfil eliminada',
    uploadFailed: 'No se pudo subir la foto',
    removeFailed: 'No se pudo quitar la foto',
  },
  {
    preview: 'Preview',
    chooseFile: 'Choose profile photo',
    save: 'Save photo',
    cancel: 'Cancel',
    upload: 'Upload photo',
    remove: 'Remove photo',
    hint: (maxMb: number) => `PNG, JPEG or WebP up to ${maxMb} MB.`,
    uploaded: 'Profile photo updated',
    removed: 'Profile photo removed',
    uploadFailed: 'The photo could not be uploaded',
    removeFailed: 'The photo could not be removed',
  },
);
