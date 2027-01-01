import { defineMessages } from '@corelog/core';

export const INVITE_LINKS_PANEL_MESSAGES = defineMessages(
  {
    title: 'Enlaces de invitación',
    description:
      'Este enlace solo se muestra una vez. Cópialo y compártelo ahora. Si lo pierdes, reenvía la invitación para generar uno nuevo; el anterior dejará de funcionar.',
    hide: 'Ocultar',
    linkOf: (email: string) => `Enlace de ${email}`,
    copyTooltip: 'Copiar el enlace al portapapeles',
    copy: 'Copiar',
    copyLinkOf: (email: string) => `Copiar enlace de ${email}`,
    copied: 'Enlace copiado',
    copyFailed: 'No se pudo copiar. Selecciona el enlace y cópialo manualmente.',
  },
  {
    title: 'Invitation links',
    description:
      'This link is only shown once. Copy it and share it now. If you lose it, resend the invitation to generate a new one; the previous link will stop working.',
    hide: 'Hide',
    linkOf: (email: string) => `Link for ${email}`,
    copyTooltip: 'Copy the link to the clipboard',
    copy: 'Copy',
    copyLinkOf: (email: string) => `Copy link for ${email}`,
    copied: 'Link copied',
    copyFailed: 'Could not copy. Select the link and copy it manually.',
  },
);
