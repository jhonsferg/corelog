import { noteHeadline, type Note } from '@corelog/core';

/**
 * Headline of a note in the interface language: the untitled text replaces the core fallback. The
 * core fallback is read from an empty note, so it follows the language of the core in use.
 */
export function localNoteHeadline(note: Pick<Note, 'title' | 'body'>, untitled: string): string {
  const headline = noteHeadline(note);
  return headline === noteHeadline({ title: '', body: '' }) ? untitled : headline;
}
