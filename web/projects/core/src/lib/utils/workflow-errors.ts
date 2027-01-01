import { defineMessages } from '../i18n/language.service';
import { isApiError } from './api-error';

/** Messages keyed by the API error code. Server text is never translated. */
export type WorkflowErrorTexts = Readonly<Record<string, string>>;

export const WORKFLOW_ERROR_MESSAGES = defineMessages<WorkflowErrorTexts>(
  {
    'workflow.version_conflict':
      'Alguien guardó cambios en este flujo mientras lo editabas. Recarga para ver la última versión.',
    'workflow.status_in_use':
      'Hay incidencias, historial o flujos que usan este estado. Elige a qué estado pasarlos antes de eliminarlo.',
    'workflow.category_in_use':
      'No se puede cambiar la categoría: dejaría algún flujo sin un estado válido de inicio o de cierre.',
    'workflow.reassign_invalid': 'El estado elegido para recibir las incidencias no es válido.',
    'workflow.status_mapping_required':
      'Hay estados que se eliminan con incidencias dentro. Indica a qué estado pasan.',
    'workflow.invalid': 'El flujo de trabajo no es válido. Revisa los errores indicados.',
    'workflow.transition_not_allowed': 'No puedes ejecutar esta transición en esta incidencia.',
    'workflow.validation_failed': 'Faltan datos para completar esta transición.',
    'issue.status_conflict':
      'Otra persona cambió el estado de la incidencia. Se actualizó la información; inténtalo de nuevo.',
    'issue.transition_unavailable':
      'No hay una transición del flujo que lleve la incidencia a ese estado desde el actual.',
    'issue.resolution_not_found': 'La resolución elegida ya no existe. Elige otra.',
  },
  {
    'workflow.version_conflict':
      'Someone saved changes to this workflow while you were editing it. Reload to see the latest version.',
    'workflow.status_in_use':
      'Issues, history or workflows use this status. Choose where to move them before deleting it.',
    'workflow.category_in_use':
      'The category cannot be changed: it would leave a workflow without a valid start or end status.',
    'workflow.reassign_invalid': 'The status chosen to receive the issues is not valid.',
    'workflow.status_mapping_required':
      'Some statuses are being deleted with issues in them. Choose the status they move to.',
    'workflow.invalid': 'The workflow is not valid. Review the errors shown.',
    'workflow.transition_not_allowed': 'You cannot run this transition on this issue.',
    'workflow.validation_failed': 'Some data is missing to complete this transition.',
    'issue.status_conflict':
      'Someone else changed the status of the issue. The information was updated; try again.',
    'issue.transition_unavailable':
      'No workflow transition leads the issue from its current status to that one.',
    'issue.resolution_not_found': 'The chosen resolution no longer exists. Choose another.',
  },
);

export const TRANSITION_FALLBACK_MESSAGES = defineMessages(
  'No se pudo cambiar el estado. Inténtalo de nuevo.',
  'The status could not be changed. Try again.',
);

/**
 * Spanish message for a workflow failure, keyed by the API code. Falls back to the server text.
 * Pass the texts of the current language to translate the client messages.
 */
export function workflowErrorMessage(
  error: unknown,
  fallback: string,
  texts: WorkflowErrorTexts = WORKFLOW_ERROR_MESSAGES.es,
): string {
  if (!isApiError(error)) return fallback;
  return texts[error.code] ?? (error.message || fallback);
}

/** True when the error is the optimistic-locking conflict of a workflow save. */
export function isWorkflowVersionConflict(error: unknown): boolean {
  return isApiError(error) && error.code === 'workflow.version_conflict';
}

/** Message shown after a transition failed, with the situations the user can act on. */
export function transitionErrorMessage(
  error: unknown,
  texts: WorkflowErrorTexts = WORKFLOW_ERROR_MESSAGES.es,
  fallback = TRANSITION_FALLBACK_MESSAGES.es,
): string {
  return workflowErrorMessage(error, fallback, texts);
}
