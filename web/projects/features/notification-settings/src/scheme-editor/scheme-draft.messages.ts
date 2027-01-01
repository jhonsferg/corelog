import { defineMessages } from '@corelog/core';

export const SCHEME_DRAFT_MESSAGES = defineMessages(
  {
    groups: {
      issues: 'Incidencias',
      comments: 'Comentarios y menciones',
      time: 'Tiempo',
      releases: 'Versiones y sprints',
      filters: 'Filtros',
    },
    events: {
      issue_created: {
        label: 'Se crea una incidencia',
        hint: 'Alguien registra una incidencia nueva.',
      },
      issue_assigned: {
        label: 'Se asigna una incidencia',
        hint: 'Una incidencia cambia de responsable.',
      },
      issue_updated: {
        label: 'Se edita una incidencia',
        hint: 'Cambian campos como el título, la prioridad o la fecha.',
      },
      issue_transitioned: {
        label: 'Cambia de estado',
        hint: 'La incidencia pasa a otro estado del flujo.',
      },
      issue_resolved: {
        label: 'Se resuelve una incidencia',
        hint: 'La incidencia se marca como resuelta.',
      },
      issue_commented: {
        label: 'Nuevo comentario',
        hint: 'Alguien comenta en una incidencia.',
      },
      issue_mentioned: {
        label: 'Te mencionan',
        hint: 'Alguien escribe una mención con @.',
      },
      comment_edited: {
        label: 'Se edita un comentario',
        hint: 'Un comentario ya publicado cambia.',
      },
      worklog_logged: {
        label: 'Se registra tiempo',
        hint: 'Alguien anota tiempo trabajado en una incidencia.',
      },
      version_released: {
        label: 'Se publica una versión',
        hint: 'Una versión del proyecto se marca como publicada.',
      },
      sprint_started: {
        label: 'Empieza un sprint',
        hint: 'Se inicia un sprint.',
      },
      sprint_completed: {
        label: 'Termina un sprint',
        hint: 'Se cierra un sprint.',
      },
      filter_subscription: {
        label: 'Suscripción de un filtro',
        hint: 'Llega el resumen programado de un filtro guardado.',
      },
    },
    channels: {
      in_app: 'En la aplicación',
      email: 'Correo',
    },
    recipients: {
      reporter: 'Quien reportó',
      assignee: 'Responsable',
      watchers: 'Seguidores',
      project_lead: 'Líder del proyecto',
      component_lead: 'Líder del componente',
      mentioned: 'Personas mencionadas',
      reply_target: 'Autor del comentario respondido',
    },
    roles: {
      lead: 'Líderes del proyecto',
      contributor: 'Colaboradores',
      viewer: 'Observadores',
    },
    team: (name: string) => `Equipo ${name}`,
    role: (name: string) => `Rol ${name}`,
  },
  {
    groups: {
      issues: 'Issues',
      comments: 'Comments and mentions',
      time: 'Time',
      releases: 'Versions and sprints',
      filters: 'Filters',
    },
    events: {
      issue_created: {
        label: 'An issue is created',
        hint: 'Someone logs a new issue.',
      },
      issue_assigned: {
        label: 'An issue is assigned',
        hint: 'An issue changes owner.',
      },
      issue_updated: {
        label: 'An issue is edited',
        hint: 'Fields such as the title, priority or date change.',
      },
      issue_transitioned: {
        label: 'Changes status',
        hint: 'The issue moves to another status in the workflow.',
      },
      issue_resolved: {
        label: 'An issue is resolved',
        hint: 'The issue is marked as resolved.',
      },
      issue_commented: {
        label: 'New comment',
        hint: 'Someone comments on an issue.',
      },
      issue_mentioned: {
        label: 'You are mentioned',
        hint: 'Someone writes a mention with @.',
      },
      comment_edited: {
        label: 'A comment is edited',
        hint: 'A published comment changes.',
      },
      worklog_logged: {
        label: 'Time is logged',
        hint: 'Someone records time worked on an issue.',
      },
      version_released: {
        label: 'A version is released',
        hint: 'A project version is marked as released.',
      },
      sprint_started: {
        label: 'A sprint starts',
        hint: 'A sprint is started.',
      },
      sprint_completed: {
        label: 'A sprint ends',
        hint: 'A sprint is closed.',
      },
      filter_subscription: {
        label: 'Filter subscription',
        hint: 'The scheduled digest of a saved filter arrives.',
      },
    },
    channels: {
      in_app: 'In the app',
      email: 'Email',
    },
    recipients: {
      reporter: 'Reporter',
      assignee: 'Assignee',
      watchers: 'Watchers',
      project_lead: 'Project lead',
      component_lead: 'Component lead',
      mentioned: 'Mentioned people',
      reply_target: 'Author of the replied comment',
    },
    roles: {
      lead: 'Project leads',
      contributor: 'Contributors',
      viewer: 'Viewers',
    },
    team: (name: string) => `Team ${name}`,
    role: (name: string) => `Role ${name}`,
  },
);
