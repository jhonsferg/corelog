import { OrgRole } from '../models/organization.model';
import { defineMessages } from '../i18n/language.service';
import { asApiError } from './api-error';

export const ROLE_LABEL_MESSAGES = defineMessages<Readonly<Record<OrgRole, string>>>(
  {
    owner: 'Propietario',
    admin: 'Administrador',
    member: 'Miembro',
    guest: 'Invitado',
  },
  {
    owner: 'Owner',
    admin: 'Administrator',
    member: 'Member',
    guest: 'Guest',
  },
);

/** Spanish role labels, kept for callers that render outside a language context. */
export const ROLE_LABELS: Readonly<Record<OrgRole, string>> = ROLE_LABEL_MESSAGES.es;

/** Role choices for invitations. Owners are granted by transfer, not by invitation. */
export const INVITABLE_ROLE_OPTIONS: readonly {
  readonly value: OrgRole;
  readonly label: string;
}[] = (['admin', 'member', 'guest'] as const).map((role) => ({
  value: role,
  label: ROLE_LABELS[role],
}));

export const ROLE_DESCRIPTION_MESSAGES = defineMessages<Readonly<Record<OrgRole, string>>>(
  {
    owner: 'Control total de la organización.',
    admin: 'Gestiona miembros, invitaciones y configuración.',
    member: 'Trabaja en los proyectos y equipos a los que se le asigna.',
    guest: 'Acceso limitado a lo que se le comparte.',
  },
  {
    owner: 'Full control of the organization.',
    admin: 'Manages members, invitations and settings.',
    member: 'Works on the projects and teams they are assigned to.',
    guest: 'Limited access to what is shared with them.',
  },
);

export const ROLE_DESCRIPTIONS: Readonly<Record<OrgRole, string>> = ROLE_DESCRIPTION_MESSAGES.es;

export interface InvitationErrorTexts {
  readonly emailMismatchFor: (email: string) => string;
  readonly emailMismatch: string;
  readonly invitationUsed: string;
  readonly invitationRevoked: string;
  readonly invitationExpired: string;
  readonly alreadyMember: string;
  readonly invitationNotFound: string;
  readonly unknown: string;
}

export const INVITATION_ERROR_MESSAGES = defineMessages<InvitationErrorTexts>(
  {
    emailMismatchFor: (email) =>
      `Esta invitación es para ${email}. Inicia sesión con esa cuenta para aceptarla.`,
    emailMismatch: 'Esta invitación es para otra cuenta. Inicia sesión con la cuenta invitada.',
    invitationUsed: 'Esta invitación ya se ha utilizado.',
    invitationRevoked:
      'Esta invitación fue revocada. Pide a un administrador que te envíe una nueva.',
    invitationExpired: 'La invitación ha caducado. Pide a un administrador un enlace nuevo.',
    alreadyMember: 'Ya eres miembro de esta organización.',
    invitationNotFound: 'Este enlace no es válido.',
    unknown: 'No se pudo completar la operación. Inténtalo de nuevo.',
  },
  {
    emailMismatchFor: (email) =>
      `This invitation is for ${email}. Sign in with that account to accept it.`,
    emailMismatch: 'This invitation is for another account. Sign in with the invited account.',
    invitationUsed: 'This invitation has already been used.',
    invitationRevoked: 'This invitation was revoked. Ask an administrator to send you a new one.',
    invitationExpired: 'The invitation has expired. Ask an administrator for a new link.',
    alreadyMember: 'You are already a member of this organization.',
    invitationNotFound: 'This link is not valid.',
    unknown: 'The operation could not be completed. Try again.',
  },
);

export interface OrgCreateErrorTexts {
  readonly limitReached: string;
  readonly slugTaken: string;
  readonly slugReserved: string;
  readonly unknown: string;
}

export const ORG_CREATE_ERROR_MESSAGES = defineMessages<OrgCreateErrorTexts>(
  {
    limitReached: 'Has alcanzado el máximo de organizaciones que puedes crear (5).',
    slugTaken: 'Ese identificador ya está en uso. Elige otro.',
    slugReserved: 'Ese identificador está reservado. Elige otro.',
    unknown: 'No se pudo crear la organización. Inténtalo de nuevo.',
  },
  {
    limitReached: 'You have reached the maximum number of organizations you can create (5).',
    slugTaken: 'That identifier is already in use. Choose another.',
    slugReserved: 'That identifier is reserved. Choose another.',
    unknown: 'The organization could not be created. Try again.',
  },
);

/**
 * Message for an invitation-acceptance failure, keyed by the API code. Spanish by default.
 * Field errors are mapped separately.
 */
export function invitationErrorMessage(
  error: unknown,
  invitedEmail?: string,
  texts: InvitationErrorTexts = INVITATION_ERROR_MESSAGES.es,
): string {
  const apiError = asApiError(error);
  switch (apiError.code) {
    case 'org.email_mismatch':
      return invitedEmail ? texts.emailMismatchFor(invitedEmail) : texts.emailMismatch;
    case 'org.invitation_used':
      return texts.invitationUsed;
    case 'org.invitation_revoked':
      return texts.invitationRevoked;
    case 'org.invitation_expired':
      return texts.invitationExpired;
    case 'org.already_member':
      return texts.alreadyMember;
    case 'org.invitation_not_found':
      return texts.invitationNotFound;
    default:
      return apiError.code === 'unknown' ? texts.unknown : apiError.message;
  }
}

/**
 * Message for an organization create or slug failure, keyed by the API code. Spanish by default.
 * Field errors are mapped separately.
 */
export function orgCreateErrorMessage(
  error: unknown,
  texts: OrgCreateErrorTexts = ORG_CREATE_ERROR_MESSAGES.es,
): string {
  const apiError = asApiError(error);
  switch (apiError.code) {
    case 'org.limit_reached':
      return texts.limitReached;
    case 'org.slug_taken':
      return texts.slugTaken;
    case 'org.slug_reserved':
      return texts.slugReserved;
    default:
      return apiError.code === 'unknown' ? texts.unknown : apiError.message;
  }
}
