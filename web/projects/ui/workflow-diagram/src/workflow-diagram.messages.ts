import { defineMessages } from '@corelog/core';

export const WORKFLOW_DIAGRAM_MESSAGES = defineMessages(
  {
    toolbar: 'Controles del diagrama',
    zoomOut: 'Alejar',
    zoomIn: 'Acercar',
    fit: 'Ajustar a la vista',
    diagram: 'Diagrama del flujo de trabajo. La tabla de transiciones contiene la misma información.',
    anyState: 'Cualquier estado',
    initialState: (label: string) => label + ', estado inicial',
  },
  {
    toolbar: 'Diagram controls',
    zoomOut: 'Zoom out',
    zoomIn: 'Zoom in',
    fit: 'Fit to view',
    diagram:
      'Workflow diagram. The transitions table contains the same information.',
    anyState: 'Any status',
    initialState: (label: string) => label + ', initial status',
  },
);
