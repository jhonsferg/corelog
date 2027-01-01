import { defineMessages } from '../i18n/language.service';
import { isApiError } from './api-error';

/** Messages keyed by the API error code. Server text is never translated. */
export type CatalogErrorTexts = Readonly<Record<string, string>>;

export const CATALOG_ERROR_MESSAGES = defineMessages<CatalogErrorTexts>(
  {
    'catalog.name_taken': 'Ya existe un elemento con ese nombre. Elige otro.',
    'catalog.hierarchy_level_taken':
      'Ya existe un tipo con ese nivel jerárquico: solo puede haber una épica y una subtarea.',
    'catalog.in_use':
      'Hay incidencias que usan este elemento. Elige a qué elemento moverlas antes de eliminarlo.',
    'catalog.reassign_target_invalid':
      'El elemento elegido para recibir las incidencias no es válido.',
    'catalog.reassign_to_self': 'Elige un elemento distinto del que vas a eliminar.',
    'catalog.last_required_item':
      'No se puede eliminar: es el último elemento obligatorio. La épica y la subtarea siempre deben existir, y cada catálogo necesita al menos un elemento.',
    'catalog.order_mismatch':
      'El orden no coincide con el catálogo actual. Recarga la página e inténtalo de nuevo.',
    'project.issue_types_required':
      'El proyecto necesita al menos un tipo estándar, la épica y la subtarea.',
  },
  {
    'catalog.name_taken': 'An item with that name already exists. Choose another.',
    'catalog.hierarchy_level_taken':
      'A type with that hierarchy level already exists: there can only be one epic and one subtask.',
    'catalog.in_use':
      'Issues use this item. Choose which item they move to before deleting it.',
    'catalog.reassign_target_invalid': 'The item chosen to receive the issues is not valid.',
    'catalog.reassign_to_self': 'Choose an item other than the one you are deleting.',
    'catalog.last_required_item':
      'It cannot be deleted: it is the last required item. The epic and the subtask must always exist, and each catalog needs at least one item.',
    'catalog.order_mismatch':
      'The order does not match the current catalog. Reload the page and try again.',
    'project.issue_types_required':
      'The project needs at least one standard type, the epic and the subtask.',
  },
);

/**
 * Spanish message for a catalog failure, keyed by the API code. Falls back to the server text.
 * Pass the texts of the current language to translate the client messages.
 */
export function catalogErrorMessage(
  error: unknown,
  fallback: string,
  texts: CatalogErrorTexts = CATALOG_ERROR_MESSAGES.es,
): string {
  if (!isApiError(error)) return fallback;
  return texts[error.code] ?? (error.message || fallback);
}
