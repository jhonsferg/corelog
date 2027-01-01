import { NOTE_TAGS_MAX, NOTE_TAG_MAX, normalizeNoteTags } from '@corelog/core';

/** Why an entry was rejected: over the length limit or over the count limit. */
export type NoteTagError = 'too_long' | 'too_many';

export interface TagAddResult {
  /** Tags after adding what was valid. */
  readonly tags: string[];
  /** Reason of the first rejected entry, or null when every entry was accepted. */
  readonly error: NoteTagError | null;
}

/**
 * Adds the tags typed in a field (separated by commas) to the current ones. Tags are trimmed,
 * lowercased and never repeated; entries over the length or count limit are rejected with a reason.
 */
export function addNoteTags(current: readonly string[], typed: string): TagAddResult {
  const tags = [...current];
  let error: NoteTagError | null = null;
  for (const tag of normalizeNoteTags(typed.split(','))) {
    if (tags.includes(tag)) continue;
    if (tag.length > NOTE_TAG_MAX) {
      error ??= 'too_long';
    } else if (tags.length >= NOTE_TAGS_MAX) {
      error ??= 'too_many';
    } else {
      tags.push(tag);
    }
  }
  return { tags, error };
}
