import { HttpClient } from '@angular/common/http';
import { DOCUMENT, Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';

/** `table-report` is a PDF, `table-workbook` an XLSX (see docs/documents.md). */
export type DocumentTemplateId = 'table-report' | 'table-workbook';

/** A table to render. Every cell is text; each row has one cell per column. */
export interface DocumentTable {
  readonly title: string;
  readonly columns: readonly string[];
  readonly rows: readonly (readonly string[])[];
}

/** Generates files from tables through the stateless documents API. */
@Injectable({ providedIn: 'root' })
export class DocumentsApiService {
  private readonly http = inject(HttpClient);
  private readonly document = inject(DOCUMENT);
  private readonly baseUrl = `${inject(API_URL)}/documents`;

  /** Generates the file on the server and saves it as a browser download named `fileName`. */
  generate(
    templateId: DocumentTemplateId,
    table: DocumentTable,
    fileName: string,
  ): Observable<void> {
    const body = {
      template_id: templateId,
      title: table.title,
      columns: table.columns,
      rows: table.rows,
    };
    return this.http
      .post(this.baseUrl, body, { responseType: 'blob' })
      .pipe(map((blob) => this.saveBlob(blob, fileName)));
  }

  /** Saves a blob through a temporary object URL, as a browser download. */
  private saveBlob(blob: Blob, fileName: string): void {
    const view = this.document.defaultView;
    if (!view) {
      return;
    }
    const url = view.URL.createObjectURL(blob);
    const link = this.document.createElement('a');
    link.href = url;
    link.download = fileName;
    link.click();
    view.URL.revokeObjectURL(url);
  }
}
