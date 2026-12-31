import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { IMPORT_EXPORT_ROUTE_MESSAGES } from './import-export.messages';

/** Import section of the project settings, mounted under `import`. */
export const IMPORT_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(IMPORT_EXPORT_ROUTE_MESSAGES)().importTitle,
    loadComponent: () => import('./import-page/import-page').then((m) => m.ImportPage),
  },
];

/** Export section of the project settings, mounted under `export`. */
export const EXPORT_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(IMPORT_EXPORT_ROUTE_MESSAGES)().exportTitle,
    loadComponent: () => import('./export-page/export-page').then((m) => m.ExportPage),
  },
];
