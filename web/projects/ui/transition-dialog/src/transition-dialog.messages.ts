import { defineMessages, fieldLabel } from '@corelog/core';

export const TRANSITION_DIALOG_MESSAGES = defineMessages(
  {
    heading: 'Cambiar estado',
    movesTo: (target: string) => 'Pasa a «' + target + '»',
    requiredField: 'Este campo es obligatorio.',
    commentRequired: 'Escribe un comentario.',
    resolutionRequired: 'Elige una resolución.',
    assigneeRequired: 'Elige una persona.',
    commentLabel: 'Comentario',
    resolutionLabel: 'Resolución',
    resolutionPlaceholder: 'Elige una resolución',
    assigneeLabel: 'Responsable',
    personPlaceholder: 'Elige una persona',
    cancel: 'Cancelar',
    /** Field names: the ones without an entry use the core label. */
    fieldName: (name: string): string => fieldLabel(name),
  },
  {
    heading: 'Change status',
    movesTo: (target: string) => 'Moves to «' + target + '»',
    requiredField: 'This field is required.',
    commentRequired: 'Write a comment.',
    resolutionRequired: 'Choose a resolution.',
    assigneeRequired: 'Choose a person.',
    commentLabel: 'Comment',
    resolutionLabel: 'Resolution',
    resolutionPlaceholder: 'Choose a resolution',
    assigneeLabel: 'Assignee',
    personPlaceholder: 'Choose a person',
    cancel: 'Cancel',
    fieldName: (name: string): string => {
      const names: Readonly<Record<string, string>> = {
        story_points: 'Story points',
        due_date: 'Due date',
        start_date: 'Start date',
        flagged: 'Flagged',
      };
      return names[name] ?? fieldLabel(name);
    },
  },
);
