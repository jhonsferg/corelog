import type { KanbanActivity } from '@corelog/core';

/** Shown instead of the actor's name once the account is gone. */
export const UNKNOWN_ACTOR = 'Cuenta eliminada';

/** Sentence for each activity action. The detail is the destination list, the file name or the card title. */
const ACTIVITY_SENTENCES: Readonly<Record<string, (detail: string) => string>> = {
  'list.created': (detail) => `creó la lista ${quote(detail)}`,
  'card.created': (detail) => `creó la tarjeta ${quote(detail)}`,
  'card.renamed': (detail) => `renombró la tarjeta ${quote(detail)}`,
  'card.moved': (detail) => `movió una tarjeta a ${quote(detail)}`,
  'card.archived': (detail) => `archivó la tarjeta ${quote(detail)}`,
  'card.restored': (detail) => `recuperó la tarjeta ${quote(detail)}`,
  'card.deleted': (detail) => `eliminó la tarjeta ${quote(detail)}`,
  'card.due': (detail) => `cambió la fecha límite de ${quote(detail)}`,
  'card.assigned': (detail) => `cambió los responsables de ${quote(detail)}`,
  'comment.added': (detail) => `comentó en ${quote(detail)}`,
  'attachment.added': (detail) => `adjuntó ${quote(detail)}`,
  'attachment.removed': (detail) => `quitó el adjunto ${quote(detail)}`,
};

function quote(detail: string): string {
  return detail ? `«${detail}»` : '';
}

/** The Spanish sentence for an entry. Unknown actions show the raw code, so nothing is hidden. */
export function describeActivity(entry: KanbanActivity): string {
  const sentence = ACTIVITY_SENTENCES[entry.action];
  if (sentence === undefined)
    return entry.detail ? `${entry.action} ${entry.detail}` : entry.action;
  return sentence(entry.detail ?? '');
}
