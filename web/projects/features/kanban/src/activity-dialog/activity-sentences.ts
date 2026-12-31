import type { KanbanActivity, Language } from '@corelog/core';

import { ACTIVITY_MESSAGES } from './activity-dialog.messages';

/** The sentence for each activity action, given the detail already quoted. */
type ActivitySentences = Readonly<Record<string, (quoted: string) => string>>;

/** The name shown instead of the actor's once the account is gone, in the given language. */
export function unknownActor(language: Language = 'es'): string {
  return ACTIVITY_MESSAGES[language].unknownActor;
}

/**
 * The sentence for an entry in the given language. The detail is the destination list, the file
 * name or the card title. Unknown actions show the raw code, so nothing is hidden.
 */
export function describeActivity(entry: KanbanActivity, language: Language = 'es'): string {
  const texts = ACTIVITY_MESSAGES[language];
  const sentences: ActivitySentences = texts.sentences;
  const quoted = texts.quote(entry.detail ?? '');
  const sentence = sentences[entry.action];
  if (sentence === undefined)
    return entry.detail ? `${entry.action} ${entry.detail}` : entry.action;
  return sentence(quoted);
}
