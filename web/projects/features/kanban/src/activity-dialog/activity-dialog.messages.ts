import { defineMessages } from '@corelog/core';

/** Texts of the board activity feed. Each sentence gets the activity's detail already quoted. */
export const ACTIVITY_MESSAGES = defineMessages(
  {
    heading: 'Actividad del tablero',
    failed: 'No se pudo cargar la actividad.',
    empty: 'Todavía no hay actividad en este tablero.',
    loading: 'Cargando actividad…',
    /** Shown instead of the actor's name once the account is gone. */
    unknownActor: 'Cuenta eliminada',
    quote: (detail: string) => (detail ? `«${detail}»` : ''),
    /** One sentence for each activity action. */
    sentences: {
      'list.created': (name: string) => `creó la lista ${name}`,
      'card.created': (name: string) => `creó la tarjeta ${name}`,
      'card.renamed': (name: string) => `renombró la tarjeta ${name}`,
      'card.moved': (name: string) => `movió una tarjeta a ${name}`,
      'card.archived': (name: string) => `archivó la tarjeta ${name}`,
      'card.restored': (name: string) => `recuperó la tarjeta ${name}`,
      'card.deleted': (name: string) => `eliminó la tarjeta ${name}`,
      'card.due': (name: string) => `cambió la fecha límite de ${name}`,
      'card.assigned': (name: string) => `cambió los responsables de ${name}`,
      'comment.added': (name: string) => `comentó en ${name}`,
      'attachment.added': (name: string) => `adjuntó ${name}`,
      'attachment.removed': (name: string) => `quitó el adjunto ${name}`,
    },
  },
  {
    heading: 'Board activity',
    failed: 'The activity could not be loaded.',
    empty: 'There is no activity on this board yet.',
    loading: 'Loading activity…',
    unknownActor: 'Deleted account',
    quote: (detail: string) => (detail ? `“${detail}”` : ''),
    sentences: {
      'list.created': (name: string) => `created the list ${name}`,
      'card.created': (name: string) => `created the card ${name}`,
      'card.renamed': (name: string) => `renamed the card ${name}`,
      'card.moved': (name: string) => `moved a card to ${name}`,
      'card.archived': (name: string) => `archived the card ${name}`,
      'card.restored': (name: string) => `restored the card ${name}`,
      'card.deleted': (name: string) => `deleted the card ${name}`,
      'card.due': (name: string) => `changed the due date of ${name}`,
      'card.assigned': (name: string) => `changed the assignees of ${name}`,
      'comment.added': (name: string) => `commented on ${name}`,
      'attachment.added': (name: string) => `attached ${name}`,
      'attachment.removed': (name: string) => `removed the attachment ${name}`,
    },
  },
);
