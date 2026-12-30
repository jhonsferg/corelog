import { isApiError } from './api-error';

const MESSAGES: Readonly<Record<string, string>> = {
  'catalog.name_taken': 'An item with that name already exists. Choose another one.',
  'catalog.hierarchy_level_taken':
    'A type with that hierarchy level already exists: there can only be one epic and one subtask type.',
  'catalog.in_use':
    'Some issues use this item. Choose which item to move them to before deleting it.',
  'catalog.reassign_target_invalid': 'The item chosen to receive the issues is not valid.',
  'catalog.reassign_to_self': 'Choose an item other than the one you are deleting.',
  'catalog.last_required_item':
    'Cannot delete: it is the last required item. The epic and the subtask must always exist, and each catalogue needs at least one item.',
  'catalog.order_mismatch':
    'The order does not match the current catalogue. Reload the page and try again.',
  'project.issue_types_required':
    'The project needs at least one standard type, the epic and the subtask.',
};

/** Spanish message for a catalog failure, keyed by the API code. Falls back to the server text. */
export function catalogErrorMessage(error: unknown, fallback: string): string {
  if (!isApiError(error)) return fallback;
  return MESSAGES[error.code] ?? (error.message || fallback);
}
