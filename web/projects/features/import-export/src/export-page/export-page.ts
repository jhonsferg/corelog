import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import {
  CurrentProjectStore,
  ImportExportApiService,
  asApiError,
  downloadFile,
  injectMessages,
  type DownloadedFile,
} from '@corelog/core';
import { CoreqlField } from '@corelog/ui/coreql-field';
import { EmptyState } from '@corelog/ui/empty-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Section } from '@corelog/ui/section';
import { Button } from 'primeng/button';
import { firstValueFrom } from 'rxjs';

import { formatBytes } from '../import-flow';

import { EXPORT_PAGE_MESSAGES } from './export-page.messages';

type Kind = 'csv' | 'json';
export type ExportPageTexts = typeof EXPORT_PAGE_MESSAGES.es;

/** Text for the answers the export endpoints give when a size cap or a bad filter stops the download. */
export function exportErrorMessage(
  status: number,
  code: string,
  fallback: string,
  texts: ExportPageTexts,
): string {
  if (status === 422 && code.includes('too_large')) return texts.tooLarge;
  if (status === 422) return texts.invalidFilter(fallback);
  if (status === 403) return texts.forbidden;
  return fallback;
}

/**
 * Export of the project: the issues as CSV (optionally narrowed by a CoreQL filter) and a full JSON copy of the
 * project. Files are fetched with the session and saved from memory, so the size is shown once they arrive.
 */
@Component({
  selector: 'app-export-page',
  imports: [Button, CoreqlField, EmptyState, LoadingSkeleton, Section],
  templateUrl: './export-page.html',
  styleUrl: './export-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ExportPage {
  private readonly api = inject(ImportExportApiService);
  private readonly current = inject(CurrentProjectStore);
  protected readonly t = injectMessages(EXPORT_PAGE_MESSAGES);

  protected readonly filter = signal('');
  protected readonly busy = signal<Kind | null>(null);
  protected readonly error = signal<{ readonly kind: Kind; readonly message: string } | null>(null);
  protected readonly done = signal<{
    readonly kind: Kind;
    readonly name: string;
    readonly size: string;
  } | null>(null);

  protected readonly ready = computed(() => this.current.permissionsLoaded());
  protected readonly canCsv = computed(() => this.current.can('export_issues'));
  protected readonly canJson = computed(() => this.current.can('edit_project'));
  protected readonly allowed = computed(() => this.canCsv() || this.canJson());

  protected async export(kind: Kind): Promise<void> {
    const project = this.current.projectId();
    if (!project || this.busy()) return;
    this.busy.set(kind);
    this.error.set(null);
    this.done.set(null);
    try {
      const file: DownloadedFile = await firstValueFrom(
        kind === 'csv'
          ? this.api.exportIssues(project, this.filter())
          : this.api.exportProject(project),
      );
      downloadFile(file.blob, file.fileName);
      this.done.set({ kind, name: file.fileName, size: formatBytes(file.blob.size) });
    } catch (failure) {
      const failed = asApiError(failure);
      this.error.set({
        kind,
        message: exportErrorMessage(failed.status, failed.code, failed.message, this.t()),
      });
    } finally {
      this.busy.set(null);
    }
  }
}
