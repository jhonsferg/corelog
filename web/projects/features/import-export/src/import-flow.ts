import type { ImportJob, ImportJobStatus, ImportSource } from '@corelog/core';

/** Largest file the server accepts. */
export const MAX_IMPORT_BYTES = 10 * 1024 * 1024;

export interface ImportSourceInfo {
  /** Name shown on the choice. */
  readonly label: string;
  /** How to export the file from that tool, in Spanish. */
  readonly howTo: string;
  /** Extension of the file the tool produces. */
  readonly extension: 'csv' | 'json';
}

/** What the person needs to know for each tool. The generic CSV stays the default. */
export const IMPORT_SOURCES: Readonly<Record<ImportSource, ImportSourceInfo>> = {
  csv: {
    label: 'CSV genérico',
    howTo: 'Cualquier herramienta que exporte CSV con los títulos en la primera fila.',
    extension: 'csv',
  },
  jira: {
    label: 'Jira',
    howTo: 'En Jira, en la búsqueda de incidencias, exporta a «CSV (todos los campos)».',
    extension: 'csv',
  },
  trello: {
    label: 'Trello',
    howTo:
      'En Trello, abre el menú del tablero, elige Imprimir y exportar, y luego «Exportar JSON».',
    extension: 'json',
  },
  linear: {
    label: 'Linear',
    howTo: 'En Linear, exporta las incidencias a CSV desde la vista de incidencias.',
    extension: 'csv',
  },
  asana: {
    label: 'Asana',
    howTo: 'En Asana, abre el proyecto, elige Exportar/Imprimir y descarga el CSV.',
    extension: 'csv',
  },
  clickup: {
    label: 'ClickUp',
    howTo: 'En ClickUp, abre la lista, elige Exportar y después CSV.',
    extension: 'csv',
  },
};

/** Value of the file input's accept attribute for a source. */
export function acceptFor(source: ImportSource): string {
  return IMPORT_SOURCES[source].extension === 'json' ? '.json,application/json' : '.csv,text/csv';
}

/** Message for a file that cannot be imported from `source`, or null when it can be uploaded. */
export function checkImportFile(
  file: Pick<File, 'name' | 'size'>,
  source: ImportSource = 'csv',
): string | null {
  if (IMPORT_SOURCES[source].extension === 'json') {
    if (!/\.json$/i.test(file.name)) return 'El archivo debe ser un JSON (extensión .json).';
  } else if (!/\.(csv|txt)$/i.test(file.name)) {
    return 'El archivo debe ser un CSV (extensión .csv).';
  }
  if (file.size === 0) return 'El archivo está vacío.';
  if (file.size > MAX_IMPORT_BYTES) return 'El archivo supera el máximo de 10 MiB.';
  return null;
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Number((bytes / 1024).toFixed(1))} KiB`;
  return `${Number((bytes / (1024 * 1024)).toFixed(1))} MiB`;
}

const FINISHED: readonly ImportJobStatus[] = ['done', 'failed'];

export function isFinished(job: Pick<ImportJob, 'status'>): boolean {
  return FINISHED.includes(job.status);
}

/** Wait before asking for the progress again: every 2 s at first, slowing down after a while up to 8 s. */
export function pollDelay(attempt: number): number {
  return attempt < 5 ? 2000 : Math.min(2000 + (attempt - 4) * 500, 8000);
}

/** Share of rows handled, 0 to 100. */
export function progressPercent(
  job: Pick<ImportJob, 'processedRows' | 'totalRows' | 'status'>,
): number {
  if (job.status === 'done') return 100;
  if (job.totalRows <= 0) return 0;
  return Math.min(100, Math.round((job.processedRows / job.totalRows) * 100));
}

export const STATUS_TEXT: Readonly<Record<ImportJobStatus, string>> = {
  queued: 'En cola',
  validating: 'Preparando',
  running: 'Importando',
  done: 'Terminada',
  failed: 'Con errores',
};

/**
 * Search that lists what an import created: the project's issues created since the job started. The window is
 * relative (minutes back from now), so it does not depend on the time zone of the viewer.
 */
export function importIssuesQuery(
  projectKey: string,
  startedAt: string,
  now: Date = new Date(),
): string {
  const minutes = Math.max(
    1,
    Math.ceil((now.getTime() - new Date(startedAt).getTime()) / 60000) + 1,
  );
  return `project = ${projectKey} AND created >= -${minutes}m ORDER BY created DESC`;
}
