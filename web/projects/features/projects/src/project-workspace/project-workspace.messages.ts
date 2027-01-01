import { defineMessages } from '@corelog/core';

/** Texts of the project header: the failure notice, the lead line and the description toggle. */
export const PROJECT_WORKSPACE_MESSAGES = defineMessages(
  {
    loadFailed: 'No se pudo abrir el proyecto. Verifica que tengas acceso e intenta de nuevo.',
    lead: 'Responsable:',
    showLess: 'Ver menos',
    showMore: 'Ver más',
  },
  {
    loadFailed: 'The project could not be opened. Check that you have access and try again.',
    lead: 'Lead:',
    showLess: 'Show less',
    showMore: 'Show more',
  },
);
