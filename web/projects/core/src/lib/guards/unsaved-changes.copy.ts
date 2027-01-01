import { defineMessages } from '../i18n/language.service';

/** Copy of the unsaved-changes dialog (user-visible). Spanish by default. */
export const UNSAVED_CHANGES_MESSAGES = defineMessages(
  {
    title: 'Tienes cambios sin guardar',
    description: 'Si sales ahora, los cambios que no has guardado se perderán.',
    confirm: 'Salir',
    cancel: 'Seguir editando',
  },
  {
    title: 'You have unsaved changes',
    description: 'If you leave now, the changes you have not saved will be lost.',
    confirm: 'Leave',
    cancel: 'Keep editing',
  },
);

export const UNSAVED_TITLE = UNSAVED_CHANGES_MESSAGES.es.title;
export const UNSAVED_DESCRIPTION = UNSAVED_CHANGES_MESSAGES.es.description;
export const UNSAVED_CONFIRM_TEXT = UNSAVED_CHANGES_MESSAGES.es.confirm;
export const UNSAVED_CANCEL_TEXT = UNSAVED_CHANGES_MESSAGES.es.cancel;
