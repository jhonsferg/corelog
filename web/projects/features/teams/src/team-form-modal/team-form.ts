import { ValidatorFn } from '@angular/forms';

export const TEAM_NAME_MIN_LENGTH = 2;
export const TEAM_NAME_MAX_LENGTH = 120;
export const TEAM_DESCRIPTION_MAX_LENGTH = 500;

export const TEAM_NAME_LENGTH_MESSAGE = 'The name must have between 2 and 120 characters.';
export const TEAM_NAME_HELP = 'Between 2 and 120 characters.';
export const TEAM_DESCRIPTION_LENGTH_MESSAGE =
  'The description cannot be longer than 500 characters.';
export const TEAM_NAME_TAKEN_MESSAGE = 'A team with that name already exists in the organization.';
export const TEAM_SAVE_FALLBACK_MESSAGE = 'The team could not be saved.';

/** Values the form sends to the page. The color is a hex value for the API, or null for the derived color. */
export interface TeamFormValues {
  name: string;
  description: string;
  avatarColor: string | null;
}

/** Starting values of the form. */
export interface TeamFormInitial {
  name: string;
  description: string;
  avatarColor: string | null;
}

/** Trimmed name length must be between 2 and 120 characters, as the API enforces. */
export const teamNameValidator: ValidatorFn = (control) => {
  const length = String(control.value ?? '').trim().length;
  return length >= TEAM_NAME_MIN_LENGTH && length <= TEAM_NAME_MAX_LENGTH ? null : { length: true };
};
