import { defineMessages } from '@corelog/core';

export const ORG_OVERVIEW_PAGE_MESSAGES = defineMessages(
  {
    organizationFallback: 'Organización',
    subtitle: 'Resumen de la organización y accesos rápidos a su administración.',
    members: 'Miembros',
    projects: 'Proyectos',
    teams: 'Equipos',
    pendingInvitations: 'Invitaciones pendientes',
    waiting: 'Esperando respuesta',
    activityTitle: 'Actividad reciente',
    activityDescription: 'Los últimos cinco eventos del registro de auditoría.',
    loadingActivity: 'Cargando actividad...',
    activityError: 'No se pudo cargar la actividad reciente.',
    activityEmpty: 'Todavía no hay actividad registrada.',
    seeAudit: 'Ver toda la auditoría',
    adminTitle: 'Administración',
    adminDescription: 'Todo lo que puedes configurar.',
    shortcuts: {
      settings: { label: 'Configuración', hint: 'Nombre, logo, políticas y zona horaria.' },
      members: { label: 'Miembros', hint: 'Roles y accesos de las personas.' },
      invitations: {
        label: 'Invitaciones',
        hint: 'Invita a más personas y revisa las pendientes.',
      },
      catalogs: {
        label: 'Tipos, prioridades y resoluciones',
        hint: 'Catálogos de las incidencias.',
      },
      customFields: { label: 'Campos personalizados', hint: 'Datos extra para tus incidencias.' },
      statuses: { label: 'Estados', hint: 'Estados disponibles en los flujos de trabajo.' },
      notifications: { label: 'Notificaciones', hint: 'Avisos por defecto de los proyectos.' },
      audit: { label: 'Auditoría', hint: 'Quién hizo qué y cuándo.' },
      legal: {
        label: 'Documentos legales',
        hint: 'Políticas y términos que aceptan las personas.',
      },
      platformAudit: {
        label: 'Auditoría de la plataforma',
        hint: 'Registro de toda la plataforma.',
      },
      emailOutbox: { label: 'Cola de correo', hint: 'Correos salientes y reintentos.' },
      jobs: { label: 'Trabajos programados', hint: 'Tareas automáticas y su última ejecución.' },
    },
  },
  {
    organizationFallback: 'Organization',
    subtitle: 'Summary of the organization and quick access to its administration.',
    members: 'Members',
    projects: 'Projects',
    teams: 'Teams',
    pendingInvitations: 'Pending invitations',
    waiting: 'Waiting for a response',
    activityTitle: 'Recent activity',
    activityDescription: 'The last five events of the audit log.',
    loadingActivity: 'Loading activity...',
    activityError: 'The recent activity could not be loaded.',
    activityEmpty: 'There is no recorded activity yet.',
    seeAudit: 'See the whole audit log',
    adminTitle: 'Administration',
    adminDescription: 'Everything you can configure.',
    shortcuts: {
      settings: { label: 'Settings', hint: 'Name, logo, policies and time zone.' },
      members: { label: 'Members', hint: 'Roles and access of the people.' },
      invitations: {
        label: 'Invitations',
        hint: 'Invite more people and review the pending ones.',
      },
      catalogs: {
        label: 'Types, priorities and resolutions',
        hint: 'Catalogs of the issues.',
      },
      customFields: { label: 'Custom fields', hint: 'Extra data for your issues.' },
      statuses: { label: 'Statuses', hint: 'Statuses available in the workflows.' },
      notifications: { label: 'Notifications', hint: 'Default notices of the projects.' },
      audit: { label: 'Audit', hint: 'Who did what and when.' },
      legal: { label: 'Legal documents', hint: 'Policies and terms that people accept.' },
      platformAudit: {
        label: 'Platform audit',
        hint: 'Log of the whole platform.',
      },
      emailOutbox: { label: 'Email queue', hint: 'Outgoing emails and retries.' },
      jobs: { label: 'Scheduled jobs', hint: 'Automatic tasks and their last run.' },
    },
  },
);

export type OrgOverviewShortcutKey = keyof (typeof ORG_OVERVIEW_PAGE_MESSAGES)['es']['shortcuts'];
