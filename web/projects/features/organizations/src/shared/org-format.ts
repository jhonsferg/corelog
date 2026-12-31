import { Language, OrgRole } from '@corelog/core';
import type { LozengeTone } from '@corelog/ui/lozenge';

/** Tone of the role lozenge. */
export const ORG_ROLE_TONES: Readonly<Record<OrgRole, LozengeTone>> = {
  owner: 'info',
  admin: 'success',
  member: 'neutral',
  guest: 'warning',
};

/** Date-only label in the interface language; missing or invalid input shows a dash instead of "Invalid Date". */
export function formatOrgDate(iso: string | null | undefined, language: Language): string {
  if (!iso) return '—';
  const date = new Date(iso);
  return Number.isNaN(date.getTime())
    ? '—'
    : new Intl.DateTimeFormat(language, {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
      }).format(date);
}
