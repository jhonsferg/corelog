import { defineMessages } from '@corelog/core';

/** Texts of the project git connections page: the list, the creation form, the one-time secret and deletion. */
export const GIT_CONNECTIONS_PAGE_MESSAGES = defineMessages(
  {
    pageTitle: 'Integraciones Git',
    title: 'Repositorios conectados',
    description:
      'Conecta repositorios de GitHub o GitLab a este proyecto. Las ramas, commits y solicitudes que mencionen la clave de una incidencia se vinculan a ella.',
    ariaLabel: 'Conexiones Git del proyecto',
    newConnection: 'Nueva conexión',
    loadFailed: 'No se pudieron cargar las conexiones.',
    notManager: 'Solo quienes gestionan el proyecto pueden ver y cambiar sus conexiones Git.',
    archived: 'El proyecto está archivado: las conexiones son de solo lectura.',
    empty: 'Aún no hay repositorios conectados.',
    createFirst: 'Conectar el primer repositorio',
    providers: { github: 'GitHub', gitlab: 'GitLab' },
    createdOn: 'Creada el',
    remove: 'Eliminar',
    createTitle: 'Nueva conexión Git',
    providerLabel: 'Proveedor',
    providerPlaceholder: 'Elige un proveedor',
    nameLabel: 'Nombre',
    nameHint: 'Un nombre para reconocer el repositorio, por ejemplo «API backend».',
    cancel: 'Cancelar',
    save: 'Crear conexión',
    secretTitle: 'Configura el webhook',
    secretIntro:
      'Usa esta URL y este secreto en el repositorio. CoreLog enlazará las incidencias que aparezcan en sus ramas, commits y solicitudes.',
    webhookUrlLabel: 'URL del webhook',
    copyUrl: 'Copiar',
    copyUrlAria: 'Copiar la URL del webhook',
    copied: 'URL copiada.',
    copyFailed: 'No se pudo copiar la URL. Cópiala a mano.',
    secretLabel: 'Secreto de firma',
    secretWarning:
      'Este secreto solo se muestra ahora. Guárdalo en el repositorio antes de cerrar esta ventana.',
    setupSteps: {
      github: [
        'En GitHub, abre Settings > Webhooks > Add webhook.',
        'Pega la URL en Payload URL y elige application/json como Content type.',
        'Pega el secreto en Secret.',
        'En eventos, marca Push y Pull requests.',
      ],
      gitlab: [
        'En GitLab, abre Settings > Webhooks.',
        'Pega la URL en URL y el secreto en Secret token.',
        'Marca los disparadores Push events y Merge request events.',
      ],
    },
    deleteTitle: (name: string) => `¿Eliminar la conexión «${name}»?`,
    deleteDescription:
      'Se eliminarán la conexión, sus entregas y los vínculos que creó con incidencias. El repositorio dejará de enviar avisos; quita también el webhook en el repositorio.',
    deleteConfirm: 'Eliminar conexión',
    deleted: (name: string) => `Se eliminó la conexión «${name}».`,
  },
  {
    pageTitle: 'Git integrations',
    title: 'Connected repositories',
    description:
      'Connect GitHub or GitLab repositories to this project. Branches, commits and requests that mention an issue key are linked to that issue.',
    ariaLabel: 'Git connections of the project',
    newConnection: 'New connection',
    loadFailed: 'The connections could not be loaded.',
    notManager:
      'Only the people who manage the project can see and change its Git connections.',
    archived: 'The project is archived: its connections are read only.',
    empty: 'No repositories connected yet.',
    createFirst: 'Connect the first repository',
    providers: { github: 'GitHub', gitlab: 'GitLab' },
    createdOn: 'Created on',
    remove: 'Delete',
    createTitle: 'New Git connection',
    providerLabel: 'Provider',
    providerPlaceholder: 'Choose a provider',
    nameLabel: 'Name',
    nameHint: 'A name to recognise the repository, for example "API backend".',
    cancel: 'Cancel',
    save: 'Create connection',
    secretTitle: 'Set up the webhook',
    secretIntro:
      'Use this URL and this secret in the repository. CoreLog will link the issues that appear in its branches, commits and requests.',
    webhookUrlLabel: 'Webhook URL',
    copyUrl: 'Copy',
    copyUrlAria: 'Copy the webhook URL',
    copied: 'URL copied.',
    copyFailed: 'The URL could not be copied. Copy it by hand.',
    secretLabel: 'Signing secret',
    secretWarning:
      'This secret is only shown now. Save it in the repository before closing this window.',
    setupSteps: {
      github: [
        'In GitHub, open Settings > Webhooks > Add webhook.',
        'Paste the URL in Payload URL and choose application/json as Content type.',
        'Paste the secret in Secret.',
        'Under events, select Push and Pull requests.',
      ],
      gitlab: [
        'In GitLab, open Settings > Webhooks.',
        'Paste the URL in URL and the secret in Secret token.',
        'Select the triggers Push events and Merge request events.',
      ],
    },
    deleteTitle: (name: string) => `Delete the connection «${name}»?`,
    deleteDescription:
      'The connection, its deliveries and the issue links it created will be deleted. The repository will stop sending notices; remove the webhook from the repository as well.',
    deleteConfirm: 'Delete connection',
    deleted: (name: string) => `The connection «${name}» was deleted.`,
  },
);
