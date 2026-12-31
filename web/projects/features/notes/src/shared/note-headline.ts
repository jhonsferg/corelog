import { noteHeadline, type Note } from '@corelog/core';

/** What the core answers in Spanish for a note with no text at all. */
const CORE_UNTITLED = 'Nota sin título';

/** Headline of a note in the interface language: the untitled text replaces the core fallback. */
export function localNoteHeadline(note: Pick<Note, 'title' | 'body'>, untitled: string): string {
  const headline = noteHeadline(note);
  return headline === CORE_UNTITLED ? untitled : headline;
}
