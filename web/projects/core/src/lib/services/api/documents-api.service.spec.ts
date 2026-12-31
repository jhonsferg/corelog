import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { API_URL } from '../../config/api.config';
import { DocumentsApiService } from './documents-api.service';

describe('DocumentsApiService', () => {
  let api: DocumentsApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_URL, useValue: '/api' },
      ],
    });
    api = TestBed.inject(DocumentsApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('posts the table in the snake_case body of the API and asks for the file as a blob', () => {
    api
      .generate(
        'table-report',
        { title: 'Roadmap', columns: ['Lista', 'Tarjeta'], rows: [['Hecho', 'Login']] },
        'Roadmap.pdf',
      )
      .subscribe();

    const request = http.expectOne('/api/documents');
    expect(request.request.method).toBe('POST');
    expect(request.request.responseType).toBe('blob');
    expect(request.request.body).toEqual({
      template_id: 'table-report',
      title: 'Roadmap',
      columns: ['Lista', 'Tarjeta'],
      rows: [['Hecho', 'Login']],
    });
    request.flush(new Blob(['%PDF']));
  });

  it('saves the generated file as a download and releases the object URL', () => {
    const revoked: string[] = [];
    const clicks: string[] = [];
    const view = window;
    const originalCreate = view.URL.createObjectURL;
    const originalRevoke = view.URL.revokeObjectURL;
    view.URL.createObjectURL = () => 'blob:corelog-document';
    view.URL.revokeObjectURL = (url: string) => revoked.push(url);
    const originalClick = HTMLAnchorElement.prototype.click;
    HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
      clicks.push(this.download);
    };

    try {
      api
        .generate(
          'table-workbook',
          { title: 'Roadmap', columns: ['Lista'], rows: [] },
          'Roadmap.xlsx',
        )
        .subscribe();
      http.expectOne('/api/documents').flush(new Blob(['PK']));

      expect(clicks).toEqual(['Roadmap.xlsx']);
      expect(revoked).toEqual(['blob:corelog-document']);
    } finally {
      HTMLAnchorElement.prototype.click = originalClick;
      view.URL.createObjectURL = originalCreate;
      view.URL.revokeObjectURL = originalRevoke;
    }
  });
});
