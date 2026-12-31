import { defineMessages } from '@corelog/core';

export const WEBHOOKS_PAGE_MESSAGES = defineMessages(
  {
    forbiddenTitle: 'No tienes acceso a los webhooks',
    forbiddenDescription:
      'Solo los propietarios y administradores de la organización pueden gestionarlos.',
    title: 'Webhooks',
    subtitle:
      'Avisa a otros sistemas cuando algo ocurra en CoreLog: cada aviso va firmado y puedes revisar sus entregas.',
    newWebhook: 'Nuevo webhook',
    loadError: 'No se pudieron cargar los webhooks.',
    emptyTitle: 'Aún no hay webhooks',
    emptyDescription:
      'Crea uno para enviar los eventos de tus proyectos a un chat, un sistema de despliegue u otra ' +
      'aplicación.',
    createFirst: 'Crear el primer webhook',
    switchAria: (name: string, enabled: boolean) =>
      `Webhook ${name}${enabled ? ' activo' : ' desactivado'}`,
    active: 'Activo',
    inactive: 'Desactivado',
    subscribedEvents: 'Eventos suscritos',
    moreEvents: (count: number) => `+${count} más`,
    lastDelivery: 'Última entrega:',
    noDeliveryYet: 'Ninguna todavía',
    pingSent: 'Prueba enviada:',
    respondedWith: (status: number) => `el destino respondió HTTP ${status}`,
    noResponse: 'el destino no respondió',
    duration: (ms: number) => `en ${ms} ms.`,
    pingFailed: 'No se pudo enviar la prueba.',
    errorTag: 'Error',
    sendTest: 'Enviar prueba',
    deliveries: 'Entregas',
    edit: 'Editar',
    rotateSecret: 'Rotar secreto',
    remove: 'Eliminar',
    rotateTitle: (name: string) => `¿Rotar el secreto de «${name}»?`,
    rotateDescription:
      'El secreto actual dejará de ser válido de inmediato: el sistema que recibe los avisos tendrá que usar el nuevo.',
    rotateConfirm: 'Rotar secreto',
    newSecretHeading: 'Nuevo secreto de firma',
    newSecretLabel: 'El nuevo secreto',
    newSecretWarning: 'No volverás a ver este secreto. El anterior ya no es válido.',
    deleteTitle: 'Eliminar webhook',
    deleteDescription:
      'Se eliminarán el webhook y todo su historial de entregas. No se puede deshacer.',
    deleteConfirm: 'Eliminar webhook',
    deleted: (name: string) => `Se eliminó el webhook «${name}».`,
  },
  {
    forbiddenTitle: "You don't have access to webhooks",
    forbiddenDescription:
      'Only the organization owners and administrators can manage them.',
    title: 'Webhooks',
    subtitle:
      'Notify other systems when something happens in CoreLog: each notice is signed and you can review its deliveries.',
    newWebhook: 'New webhook',
    loadError: 'The webhooks could not be loaded.',
    emptyTitle: 'No webhooks yet',
    emptyDescription:
      'Create one to send the events of your projects to a chat, a deployment system or another ' +
      'application.',
    createFirst: 'Create the first webhook',
    switchAria: (name: string, enabled: boolean) =>
      `Webhook ${name}${enabled ? ' active' : ' inactive'}`,
    active: 'Active',
    inactive: 'Inactive',
    subscribedEvents: 'Subscribed events',
    moreEvents: (count: number) => `+${count} more`,
    lastDelivery: 'Last delivery:',
    noDeliveryYet: 'None yet',
    pingSent: 'Test sent:',
    respondedWith: (status: number) => `the target responded HTTP ${status}`,
    noResponse: 'the target did not respond',
    duration: (ms: number) => `in ${ms} ms.`,
    pingFailed: 'The test could not be sent.',
    errorTag: 'Error',
    sendTest: 'Send test',
    deliveries: 'Deliveries',
    edit: 'Edit',
    rotateSecret: 'Rotate secret',
    remove: 'Delete',
    rotateTitle: (name: string) => `Rotate the secret of «${name}»?`,
    rotateDescription:
      'The current secret stops being valid immediately: the system that receives the notices will have to use the new one.',
    rotateConfirm: 'Rotate secret',
    newSecretHeading: 'New signing secret',
    newSecretLabel: 'The new secret',
    newSecretWarning: 'You will not see this secret again. The previous one is no longer valid.',
    deleteTitle: 'Delete webhook',
    deleteDescription:
      'The webhook and its whole delivery history will be deleted. This cannot be undone.',
    deleteConfirm: 'Delete webhook',
    deleted: (name: string) => `The webhook «${name}» was deleted.`,
  },
);
