import { Routes } from '@angular/router';

/** Import section of the project settings, mounted under `import`. */
export const IMPORT_ROUTES: Routes = [
  {
    path: '',
    title: 'Import issues',
    loadComponent: () => import('./import-page/import-page').then((m) => m.ImportPage),
  },
];

/** Export section of the project settings, mounted under `export`. */
export const EXPORT_ROUTES: Routes = [
  {
    path: '',
    title: 'Export',
    loadComponent: () => import('./export-page/export-page').then((m) => m.ExportPage),
  },
];
