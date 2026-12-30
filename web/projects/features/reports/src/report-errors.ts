const MESSAGES: Readonly<Record<string, string>> = {
  'report.kind_unknown': 'This report does not exist.',
  'report.range_invalid':
    'The date range is not valid: the start date cannot be later than the end date.',
  'report.range_too_large': 'The date range cannot exceed 366 days. Narrow it and try again.',
  'report.param_invalid': 'One of the report parameters is not valid. Check them and try again.',
  'report.sprint_not_found': 'The chosen sprint no longer exists in this project.',
  'report.version_required': 'Choose a version to see this report.',
  'report.version_not_found': 'The chosen version no longer exists in this project.',
  'report.filter_invalid': 'The filter is not valid. Check the query and try again.',
  'report.filter_too_broad': 'The filter returns too many issues. Narrow it and try again.',
  'report.too_many_issues':
    'The report covers too many issues. Narrow the date range or add a filter.',
};

export const REPORT_LOAD_FAILED =
  'The report could not be loaded. Check your connection and try again.';
export const REPORT_EXPORT_FAILED = 'The report could not be exported to CSV. Try again.';

/** Spanish text of a failed report request: the specific `report.*` code first, then a generic message. */
export function reportErrorMessage(
  error: { readonly code?: string } | null | undefined,
  fallback = REPORT_LOAD_FAILED,
): string {
  const code = error?.code;
  return code && MESSAGES[code] ? MESSAGES[code] : fallback;
}

/** Whether the failure is a problem with the parameters (the user can fix it) rather than an outage. */
export function isReportParamError(error: { readonly code?: string } | null | undefined): boolean {
  return !!error?.code && error.code in MESSAGES && error.code !== 'report.kind_unknown';
}
