import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';

import { API_URL } from '../config/api.config';
import { CURRENT_ORG_STORAGE_KEY } from '../state/organization.store';
import { StorageService } from '../services/storage.service';

/** Request header with the active organization. The API narrows its lists to it. */
export const ORGANIZATION_HEADER = 'X-Organization-ID';

/**
 * Tells the API which organization the user is working in, so no list mixes in the data of another one.
 * The id is read from storage, where the organization store keeps the selection.
 */
export const orgScopeInterceptor: HttpInterceptorFn = (request, next) => {
  const baseUrl = inject(API_URL);
  const organizationId = inject(StorageService).getItem(CURRENT_ORG_STORAGE_KEY);
  if (!organizationId || !request.url.startsWith(baseUrl)) {
    return next(request);
  }
  return next(request.clone({ setHeaders: { [ORGANIZATION_HEADER]: organizationId } }));
};
