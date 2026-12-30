import { isApiError } from './api-error';

const MESSAGES: Readonly<Record<string, string>> = {
  'workflow.version_conflict':
    'Someone saved changes to this workflow while you were editing it. Reload to see the latest version.',
  'workflow.status_in_use':
    'Some issues, history or workflows use this status. Choose which status to move them to before deleting it.',
  'workflow.category_in_use':
    'Cannot change the category: it would leave a workflow without a valid start or end status.',
  'workflow.reassign_invalid': 'The status chosen to receive the issues is not valid.',
  'workflow.status_mapping_required':
    'Some statuses being removed still hold issues. Indicate which status they move to.',
  'workflow.invalid': 'The workflow is not valid. Review the errors shown.',
  'workflow.transition_not_allowed': 'You cannot run this transition on this issue.',
  'workflow.validation_failed': 'Data is missing to complete this transition.',
  'issue.status_conflict':
    'Someone else changed the status of the issue. The information was updated; try again.',
  'issue.transition_unavailable':
    'There is no workflow transition that takes the issue to that status from the current one.',
  'issue.resolution_not_found': 'The chosen resolution no longer exists. Choose another one.',
};

/** Spanish message for a workflow failure, keyed by the API code. Falls back to the server text. */
export function workflowErrorMessage(error: unknown, fallback: string): string {
  if (!isApiError(error)) return fallback;
  return MESSAGES[error.code] ?? (error.message || fallback);
}

/** True when the error is the optimistic-locking conflict of a workflow save. */
export function isWorkflowVersionConflict(error: unknown): boolean {
  return isApiError(error) && error.code === 'workflow.version_conflict';
}

/** Message shown after a transition failed, with the situations the user can act on. */
export function transitionErrorMessage(error: unknown): string {
  return workflowErrorMessage(error, 'The status could not be changed. Try again.');
}
