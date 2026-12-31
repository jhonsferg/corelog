import { REPORT_ERROR_MESSAGES } from './report-errors.messages';

/** The error texts in one language. */
export type ReportErrorTexts = (typeof REPORT_ERROR_MESSAGES)['es'];

const KNOWN_CODES: readonly string[] = Object.keys(REPORT_ERROR_MESSAGES.es.codes);

/** Text of a failed report request: the specific `report.*` code first, then a generic message. */
export function reportErrorMessage(
  texts: ReportErrorTexts,
  error: { readonly code?: string } | null | undefined,
  fallback = texts.loadFailed,
): string {
  const code = error?.code;
  const codes: Readonly<Record<string, string>> = texts.codes;
  return code && codes[code] ? codes[code] : fallback;
}

/** Whether the failure is a problem with the parameters (the user can fix it) rather than an outage. */
export function isReportParamError(error: { readonly code?: string } | null | undefined): boolean {
  const code = error?.code;
  return !!code && KNOWN_CODES.includes(code) && code !== 'report.kind_unknown';
}
