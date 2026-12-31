import { defineMessages } from '@corelog/core';

export const WEBHOOK_RULES_MESSAGES = defineMessages(
  {
    allEvents: 'Todos los eventos',
    pingEvent: 'Prueba (ping)',
    groups: {
      issue: 'Incidencias',
      comment: 'Comentarios',
      sprint: 'Sprints',
      version: 'Versiones',
    },
    events: {
      'issue.created': 'Se crea una incidencia',
      'issue.updated': 'Se modifica una incidencia',
      'issue.transitioned': 'Cambia de estado',
      'issue.deleted': 'Se elimina',
      'issue.restored': 'Se restaura',
      'comment.created': 'Se añade un comentario',
      'sprint.started': 'Empieza un sprint',
      'sprint.completed': 'Termina un sprint',
      'version.released': 'Se publica una versión',
    },
    urlFormat: 'Escribe una dirección completa, como https://ejemplo.com/hook.',
    urlProtocol: 'La dirección debe empezar por https:// o http://.',
    urlCredentials: 'La dirección no puede incluir usuario ni contraseña.',
    urlPrivate:
      'No se permiten direcciones privadas ni locales (localhost, 192.168.x.x, 10.x.x.x).',
    deliveries: {
      pending: 'Pendiente',
      success: 'Correcta',
      failed: 'Fallida',
      dead: 'Agotada',
    },
  },
  {
    allEvents: 'All events',
    pingEvent: 'Test (ping)',
    groups: {
      issue: 'Issues',
      comment: 'Comments',
      sprint: 'Sprints',
      version: 'Versions',
    },
    events: {
      'issue.created': 'An issue is created',
      'issue.updated': 'An issue is changed',
      'issue.transitioned': 'Changes status',
      'issue.deleted': 'Is deleted',
      'issue.restored': 'Is restored',
      'comment.created': 'A comment is added',
      'sprint.started': 'A sprint starts',
      'sprint.completed': 'A sprint ends',
      'version.released': 'A version is released',
    },
    urlFormat: 'Enter a full address, such as https://example.com/hook.',
    urlProtocol: 'The address must start with https:// or http://.',
    urlCredentials: 'The address cannot include a user name or password.',
    urlPrivate:
      'Private and local addresses are not allowed (localhost, 192.168.x.x, 10.x.x.x).',
    deliveries: {
      pending: 'Pending',
      success: 'Successful',
      failed: 'Failed',
      dead: 'Exhausted',
    },
  },
);
