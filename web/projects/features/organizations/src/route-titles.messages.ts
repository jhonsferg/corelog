import { defineMessages } from '@corelog/core';

/** Page titles of the organization routes, shown in the browser tab. */
export const ROUTE_TITLE_MESSAGES = defineMessages(
  {
    settings: 'Configuración de la organización',
    members: 'Miembros',
    catalogs: 'Tipos, prioridades y resoluciones',
    customFields: 'Campos personalizados',
    statuses: 'Estados de incidencias',
    invitations: 'Invitaciones',
    legal: 'Documentos legales',
    onboarding: 'Asistente de alta',
    overview: 'Resumen de la organización',
    emailOutbox: 'Cola de correo',
    scheduledJobs: 'Trabajos programados',
  },
  {
    settings: 'Organization settings',
    members: 'Members',
    catalogs: 'Types, priorities and resolutions',
    customFields: 'Custom fields',
    statuses: 'Issue statuses',
    invitations: 'Invitations',
    legal: 'Legal documents',
    onboarding: 'Setup assistant',
    overview: 'Organization overview',
    emailOutbox: 'Email queue',
    scheduledJobs: 'Scheduled jobs',
  },
);

export type RouteTitleKey = keyof (typeof ROUTE_TITLE_MESSAGES)['es'];
