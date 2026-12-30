import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { API_URL } from '../config/api.config';
import { CURRENT_ORG_STORAGE_KEY } from '../state/organization.store';
import { StorageService } from '../services/storage.service';
import { ORGANIZATION_HEADER, orgScopeInterceptor } from './org-scope.interceptor';

describe('orgScopeInterceptor', () => {
  let http: HttpClient;
  let backend: HttpTestingController;
  let storage: StorageService;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([orgScopeInterceptor])),
        provideHttpClientTesting(),
        { provide: API_URL, useValue: '/api/v1' },
      ],
    });
    http = TestBed.inject(HttpClient);
    backend = TestBed.inject(HttpTestingController);
    storage = TestBed.inject(StorageService);
    storage.removeItem(CURRENT_ORG_STORAGE_KEY);
  });

  function headerOf(url: string): string | null {
    http.get(url).subscribe();
    return backend.expectOne(url).request.headers.get(ORGANIZATION_HEADER);
  }

  it('sends the active organization to the API, following the selection', () => {
    storage.setItem(CURRENT_ORG_STORAGE_KEY, 'org-1');
    expect(headerOf('/api/v1/issues')).toBe('org-1');
    storage.setItem(CURRENT_ORG_STORAGE_KEY, 'org-2');
    expect(headerOf('/api/v1/search')).toBe('org-2');
  });

  it('sends nothing without a selection or outside the API', () => {
    expect(headerOf('/api/v1/issues')).toBeNull();
    storage.setItem(CURRENT_ORG_STORAGE_KEY, 'org-1');
    expect(headerOf('https://elsewhere.example/file')).toBeNull();
  });
});
