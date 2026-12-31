import { defineMessages } from '@corelog/core';

export const PRIVACY_SECTION_MESSAGES = defineMessages(
  {
    documentsTitle: 'Documentos legales',
    documentsDescription:
      'Las versiones que aceptaste. ' +
      'Los documentos obligatorios no se pueden revocar mientras uses la cuenta.',
    loadingConsents: 'Cargando tus consentimientos...',
    acceptedVersion: (version: number) => `Aceptaste la versión ${version} el`,
    newerVersion: (version: number) => `Hay una versión más reciente (${version}).`,
    pending: 'Pendiente de aceptar.',
    informative: 'Documento informativo, no requiere aceptación.',
    required: 'Obligatorio',
    read: 'Leer',
    readLabel: (title: string) => `Leer ${title}`,
    datePattern: 'dd/MM/yyyy',
    communicationsTitle: 'Comunicaciones',
    communicationsDescription:
      'Tú decides si quieres recibir novedades del producto. Puedes cambiarlo cuando quieras.',
    communicationsLabel: 'Novedades y comunicaciones del producto',
    readAuthorization: 'Leer la autorización',
    communicationsToggle: 'Recibir comunicaciones y novedades del producto',
    saveFailed: 'No se pudo guardar tu elección. Inténtalo de nuevo.',
  },
  {
    documentsTitle: 'Legal documents',
    documentsDescription:
      'The versions you accepted. Required documents cannot be revoked while you use the account.',
    loadingConsents: 'Loading your consents...',
    acceptedVersion: (version: number) => `You accepted version ${version} on`,
    newerVersion: (version: number) => `There is a newer version (${version}).`,
    pending: 'Pending acceptance.',
    informative: 'Information document, no acceptance required.',
    required: 'Required',
    read: 'Read',
    readLabel: (title: string) => `Read ${title}`,
    datePattern: 'MM/dd/yyyy',
    communicationsTitle: 'Communications',
    communicationsDescription:
      'You decide whether you want to receive product news. You can change it whenever you want.',
    communicationsLabel: 'Product news and communications',
    readAuthorization: 'Read the authorization',
    communicationsToggle: 'Receive product communications and news',
    saveFailed: 'Your choice could not be saved. Try again.',
  },
);
