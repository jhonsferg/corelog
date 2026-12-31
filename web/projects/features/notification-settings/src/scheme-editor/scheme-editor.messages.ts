import { defineMessages } from '@corelog/core';

export const SCHEME_EDITOR_MESSAGES = defineMessages(
  {
    addPlaceholder: 'Añadir destinatario',
    addPerson: 'Una persona...',
    addTeam: 'Un equipo...',
    personFallback: 'Persona de la organización',
    teamDeleted: 'eliminado',
    saved: 'Esquema de notificaciones guardado',
    checkRows: 'Revisa las filas marcadas.',
    resetFailed: 'No se pudo restablecer el esquema.',
    resetOrgDone: 'Se restableció el esquema base',
    resetProjectDone: 'El proyecto vuelve a heredar el esquema de la organización',
    readOnlyTitle: 'Solo lectura',
    readOnlyOrg: 'Solo los administradores de la organización pueden cambiar estos valores.',
    readOnlyProject: 'Solo los líderes del proyecto pueden cambiar las notificaciones.',
    introOrg:
      'Estos son los avisos por defecto de todos los proyectos de la organización. Cada proyecto ' +
      'puede personalizar los suyos. Las preferencias de cada persona siempre tienen la última palabra.',
    introProject:
      'Elige quién recibe un aviso y por qué canal cuando ocurre algo en este proyecto. Las filas ' +
      '«Heredado» siguen el esquema de la organización; al cambiar una, pasa a ser propia del ' +
      'proyecto. Las preferencias de cada persona siempre tienen la última palabra.',
    dirty: 'Tienes cambios sin guardar.',
    customCount: (count: number) => `${count} de 13 avisos personalizados.`,
    baseScheme: 'Se usa el esquema base de CoreLog.',
    inheritsOrg: 'Este proyecto sigue el esquema de la organización.',
    reset: 'Restablecer',
    discard: 'Descartar',
    save: 'Guardar cambios',
    legendEvent: 'Cuando...',
    legendChannels: 'Avisar por',
    legendRecipients: 'A quién',
    customized: 'Personalizado',
    inherited: 'Heredado',
    customize: 'Personalizar',
    customizeNamed: (label: string) => `Personalizar: ${label}`,
    channelsAria: 'Canales',
    recipientsNamed: (label: string) => `Destinatarios: ${label}`,
    nobody: 'Nadie recibe este aviso',
    removeNamed: (label: string) => `Quitar a ${label}`,
    addRecipientNamed: (label: string) => `Añadir destinatario: ${label}`,
    searchPerson: 'Buscar persona',
    teamAria: 'Equipo',
    chooseTeam: 'Elegir equipo',
    cancel: 'Cancelar',
    resetTitle: 'Restablecer las notificaciones',
    resetOrgDescription:
      'Se eliminan los cambios de la organización y vuelve el esquema base de CoreLog. Los proyectos ' +
      'que no tengan reglas propias lo usarán.',
    resetProjectDescription:
      'Se eliminan las reglas propias del proyecto y vuelve a seguir el esquema de la organización.',
    resetConfirm: 'Restablecer',
  },
  {
    addPlaceholder: 'Add recipient',
    addPerson: 'A person...',
    addTeam: 'A team...',
    personFallback: 'Organization member',
    teamDeleted: 'deleted',
    saved: 'Notification scheme saved',
    checkRows: 'Check the marked rows.',
    resetFailed: 'The scheme could not be reset.',
    resetOrgDone: 'The base scheme was restored',
    resetProjectDone: 'The project inherits the organization scheme again',
    readOnlyTitle: 'Read only',
    readOnlyOrg: 'Only organization administrators can change these values.',
    readOnlyProject: 'Only project leads can change notifications.',
    introOrg:
      'These are the default notices for all the organization projects. Each project can customize ' +
      "its own. Each person's preferences always have the last word.",
    introProject:
      'Choose who gets a notice and through which channel when something happens in this project. ' +
      '"Inherited" rows follow the organization scheme; changing one makes it the project\'s own. ' +
      "Each person's preferences always have the last word.",
    dirty: 'You have unsaved changes.',
    customCount: (count: number) => `${count} of 13 custom notices.`,
    baseScheme: 'The CoreLog base scheme is used.',
    inheritsOrg: 'This project follows the organization scheme.',
    reset: 'Reset',
    discard: 'Discard',
    save: 'Save changes',
    legendEvent: 'When...',
    legendChannels: 'Notify by',
    legendRecipients: 'To whom',
    customized: 'Custom',
    inherited: 'Inherited',
    customize: 'Customize',
    customizeNamed: (label: string) => `Customize: ${label}`,
    channelsAria: 'Channels',
    recipientsNamed: (label: string) => `Recipients: ${label}`,
    nobody: 'Nobody receives this notice',
    removeNamed: (label: string) => `Remove ${label}`,
    addRecipientNamed: (label: string) => `Add recipient: ${label}`,
    searchPerson: 'Search person',
    teamAria: 'Team',
    chooseTeam: 'Choose team',
    cancel: 'Cancel',
    resetTitle: 'Reset notifications',
    resetOrgDescription:
      'The organization changes are removed and the CoreLog base scheme comes back. Projects without ' +
      'rules of their own will use it.',
    resetProjectDescription:
      "The project's own rules are removed and it follows the organization scheme again.",
    resetConfirm: 'Reset',
  },
);
