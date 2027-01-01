import { defineMessages } from '@corelog/core';

/**
 * Checkbox wording, by position: privacy policy, data processing, terms of use, communications.
 * The English wording is a translation and needs legal review before it is published.
 */
export const LEGAL_CONSENT_GROUP_MESSAGES = defineMessages(
  {
    groupLabel: 'Consentimientos legales',
    loadError: 'No se pudieron cargar los documentos legales.',
    retry: 'Reintentar',
    loading: 'Cargando documentos legales...',
    copy: [
      {
        before: 'He leído y acepto la',
        linkLabel: 'Política de privacidad',
        after: '',
        error: 'Debes aceptar la política de privacidad para crear la cuenta.',
      },
      {
        before: 'Autorizo el',
        linkLabel: 'tratamiento de mis datos personales',
        after: 'según la política.',
        error: 'Debes autorizar el tratamiento de tus datos personales para crear la cuenta.',
      },
      {
        before: 'Acepto los',
        linkLabel: 'Términos de uso',
        after: '',
        error: 'Debes aceptar los términos de uso para crear la cuenta.',
      },
      {
        before: 'Quiero recibir',
        linkLabel: 'comunicaciones y novedades del producto',
        after: '',
        error: '',
      },
    ],
  },
  {
    groupLabel: 'Legal consents',
    loadError: 'The legal documents could not be loaded.',
    retry: 'Retry',
    loading: 'Loading legal documents...',
    copy: [
      {
        before: 'I have read and accept the',
        linkLabel: 'Privacy policy',
        after: '',
        error: 'You must accept the privacy policy to create your account.',
      },
      {
        before: 'I authorize the',
        linkLabel: 'processing of my personal data',
        after: 'as set out in the policy.',
        error: 'You must authorize the processing of your personal data to create your account.',
      },
      {
        before: 'I accept the',
        linkLabel: 'Terms of use',
        after: '',
        error: 'You must accept the terms of use to create your account.',
      },
      {
        before: 'I want to receive',
        linkLabel: 'communications and product news',
        after: '',
        error: '',
      },
    ],
  },
);
