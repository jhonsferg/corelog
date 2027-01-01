import { defineMessages } from '@corelog/core';

export const ORG_SWITCHER_MESSAGES = defineMessages(
  {
    label: 'Organizaciones',
    current: (name: string) => 'Organización actual: ' + name,
    switchOrg: 'Cambiar de organización',
    yours: 'Tus organizaciones',
    create: 'Crear organización',
    settings: 'Configuración de la organización',
  },
  {
    label: 'Organizations',
    current: (name: string) => 'Current organization: ' + name,
    switchOrg: 'Switch organization',
    yours: 'Your organizations',
    create: 'Create organization',
    settings: 'Organization settings',
  },
);
