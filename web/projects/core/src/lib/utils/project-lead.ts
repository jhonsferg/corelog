import { defineMessages } from '../i18n/language.service';

export interface ProjectLeadTexts {
  readonly noLead: string;
  readonly loading: string;
}

export const PROJECT_LEAD_MESSAGES = defineMessages<ProjectLeadTexts>(
  { noLead: 'Sin responsable', loading: 'Cargando responsable' },
  { noLead: 'No lead', loading: 'Loading lead' },
);

export const NO_LEAD_LABEL = PROJECT_LEAD_MESSAGES.es.noLead;
export const LEAD_LOADING_LABEL = PROJECT_LEAD_MESSAGES.es.loading;

export type ProjectLeadMembersStatus = 'idle' | 'loading' | 'ready' | 'error';

/** Organization members indexed by user id; only the name is needed to show the lead. */
export type ProjectLeadMembers = ReadonlyMap<string, { name: string }>;

/**
 * Display name of the project lead. Falls back to "Sin responsable" when there is no lead or the
 * name is unknown. Spanish by default.
 */
export function leadNameOf(
  leadId: string,
  members: ProjectLeadMembers,
  status: ProjectLeadMembersStatus,
  texts: ProjectLeadTexts = PROJECT_LEAD_MESSAGES.es,
): string {
  if (status === 'loading') return texts.loading;
  const name = leadId ? members.get(leadId)?.name : undefined;
  return name && name.trim() ? name : texts.noLead;
}
