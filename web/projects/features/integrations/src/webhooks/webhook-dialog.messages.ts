import { defineMessages } from '@corelog/core';

export const WEBHOOK_DIALOG_MESSAGES = defineMessages(
  {
    createdHeading: 'Webhook creado',
    editHeading: 'Editar webhook',
    newHeading: 'Nuevo webhook',
    subtitle:
      'CoreLog enviará un aviso firmado a esta dirección cuando ocurran los eventos elegidos.',
    secretLabel: 'El secreto de firma',
    secretWarning:
      'No volverás a ver este secreto. Úsalo para verificar la firma X-CoreLog-Signature de cada aviso.',
    name: 'Nombre',
    namePlaceholder: 'Por ejemplo: Avisos al chat del equipo',
    targetAddress: 'Dirección de destino',
    urlValid: 'Dirección válida.',
    urlHint:
      'Debe ser http o https. Las direcciones privadas o locales (localhost, 192.168.x.x, 10.x.x.x) ' +
      'están bloqueadas.',
    eventsLegend: 'Eventos que se envían',
    allEvents: 'Todos los eventos',
    allEventsHint: '(incluidos los que se añadan más adelante)',
    chooseEvent: 'Elige al menos un evento.',
    project: 'Proyecto',
    optional: 'opcional',
    allProjects: 'Todos los proyectos de la organización',
    projectHint: 'Con un proyecto, solo se envían los eventos de ese proyecto.',
    coreqlFilter: 'Filtro CoreQL',
    coreqlAria: 'Filtro CoreQL del webhook',
    coreqlPlaceholder: 'Por ejemplo: priority = High',
    coreqlHint: 'Solo se envían los eventos de incidencias que cumplan la consulta.',
    active: 'Activo (si lo apagas, CoreLog no envía avisos)',
    cancel: 'Cancelar',
    saveChanges: 'Guardar cambios',
    createWebhook: 'Crear webhook',
  },
  {
    createdHeading: 'Webhook created',
    editHeading: 'Edit webhook',
    newHeading: 'New webhook',
    subtitle:
      'CoreLog will send a signed notice to this address when the chosen events happen.',
    secretLabel: 'The signing secret',
    secretWarning:
      'You will not see this secret again. Use it to verify the X-CoreLog-Signature of each notice.',
    name: 'Name',
    namePlaceholder: 'For example: Notices to the team chat',
    targetAddress: 'Target address',
    urlValid: 'Valid address.',
    urlHint:
      'It must be http or https. Private or local addresses (localhost, 192.168.x.x, 10.x.x.x) ' +
      'are blocked.',
    eventsLegend: 'Events to send',
    allEvents: 'All events',
    allEventsHint: '(including those added later)',
    chooseEvent: 'Choose at least one event.',
    project: 'Project',
    optional: 'optional',
    allProjects: 'All the organization projects',
    projectHint: "With a project, only that project's events are sent.",
    coreqlFilter: 'CoreQL filter',
    coreqlAria: 'CoreQL filter for the webhook',
    coreqlPlaceholder: 'For example: priority = High',
    coreqlHint: 'Only issue events that match the query are sent.',
    active: 'Active (if you turn it off, CoreLog sends no notices)',
    cancel: 'Cancel',
    saveChanges: 'Save changes',
    createWebhook: 'Create webhook',
  },
);
