import { defineMessages } from '@corelog/core';

/** Texts of a failed report request, by the `report.*` code the server answers with. */
export const REPORT_ERROR_MESSAGES = defineMessages(
  {
    codes: {
      'report.kind_unknown': 'Este informe no existe.',
      'report.range_invalid':
        'El rango de fechas no es válido: la fecha de inicio no puede ser posterior a la de fin.',
      'report.range_too_large':
        'El rango de fechas no puede superar 366 días. Acótalo e inténtalo de nuevo.',
      'report.param_invalid':
        'Uno de los parámetros del informe no es válido. Revísalos e inténtalo de nuevo.',
      'report.sprint_not_found': 'El sprint elegido ya no existe en este proyecto.',
      'report.version_required': 'Elige una versión para ver este informe.',
      'report.version_not_found': 'La versión elegida ya no existe en este proyecto.',
      'report.filter_invalid': 'El filtro no es válido. Revisa la consulta e inténtalo de nuevo.',
      'report.filter_too_broad':
        'El filtro devuelve demasiadas incidencias. Acótalo e inténtalo de nuevo.',
      'report.too_many_issues':
        'El informe abarca demasiadas incidencias. Acota el rango de fechas o añade un filtro.',
    },
    loadFailed: 'No se pudo cargar el informe. Comprueba tu conexión e inténtalo de nuevo.',
    exportFailed: 'No se pudo exportar el informe a CSV. Inténtalo de nuevo.',
  },
  {
    codes: {
      'report.kind_unknown': 'This report does not exist.',
      'report.range_invalid':
        'The date range is not valid: the start date cannot be after the end date.',
      'report.range_too_large':
        'The date range cannot be longer than 366 days. Narrow it and try again.',
      'report.param_invalid':
        'One of the report parameters is not valid. Check them and try again.',
      'report.sprint_not_found': 'The chosen sprint no longer exists in this project.',
      'report.version_required': 'Choose a version to see this report.',
      'report.version_not_found': 'The chosen version no longer exists in this project.',
      'report.filter_invalid': 'The filter is not valid. Check the query and try again.',
      'report.filter_too_broad': 'The filter returns too many issues. Narrow it and try again.',
      'report.too_many_issues':
        'The report covers too many issues. Narrow the date range or add a filter.',
    },
    loadFailed: 'The report could not be loaded. Check your connection and try again.',
    exportFailed: 'The report could not be exported to CSV. Try again.',
  },
);
