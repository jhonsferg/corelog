import { Route, Routes } from '@angular/router';
import { unsavedChangesGuard } from '@corelog/core';

import { routeTitle } from '../project-routes.messages';

/** Sections of the settings shell that belong to the projects feature. */
const OWN_SECTIONS: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'details' },
  {
    path: 'details',
    title: routeTitle((copy) => copy.details),
    canDeactivate: [unsavedChangesGuard],
    loadComponent: () => import('./details/project-details-page').then((m) => m.ProjectDetailsPage),
  },
  {
    path: 'access',
    title: routeTitle((copy) => copy.access),
    loadComponent: () => import('./access/project-access-page').then((m) => m.ProjectAccessPage),
  },
  {
    path: 'roles',
    title: routeTitle((copy) => copy.roles),
    loadComponent: () => import('./roles/project-roles-page').then((m) => m.ProjectRolesPage),
  },
  {
    path: 'permissions',
    title: routeTitle((copy) => copy.permissions),
    canDeactivate: [unsavedChangesGuard],
    loadComponent: () =>
      import('./permissions/project-permissions-matrix-page').then(
        (m) => m.ProjectPermissionsMatrixPage,
      ),
  },
  {
    path: 'issue-types',
    title: routeTitle((copy) => copy.issueTypes),
    loadComponent: () =>
      import('./issue-types/project-issue-types-page').then((m) => m.ProjectIssueTypesPage),
  },
  {
    path: 'versions',
    title: routeTitle((copy) => copy.versions),
    loadComponent: () =>
      import('./versions/project-versions-page').then((m) => m.ProjectVersionsPage),
  },
  {
    path: 'components',
    title: routeTitle((copy) => copy.components),
    loadComponent: () =>
      import('./components/project-components-page').then((m) => m.ProjectComponentsPage),
  },
  {
    path: 'fields',
    title: routeTitle((copy) => copy.fields),
    loadComponent: () => import('./fields/project-fields-page').then((m) => m.ProjectFieldsPage),
  },
];

const DANGER_SECTION: Route = {
  path: 'danger',
  title: routeTitle((copy) => copy.danger),
  loadComponent: () => import('./danger/project-danger-page').then((m) => m.ProjectDangerPage),
};

/**
 * The project settings shell (`/projects/:key/settings/...`). Sections that belong to other
 * features (workflow, notifications, automation, import and export) are passed in by the
 * application, which keeps this feature free of imports from other features.
 */
export function createProjectSettingsRoute(extraSections: Routes): Route {
  return {
    path: 'settings',
    title: routeTitle((copy) => copy.settings),
    loadComponent: () => import('./project-settings-shell').then((m) => m.ProjectSettingsShell),
    children: [...OWN_SECTIONS, ...extraSections, DANGER_SECTION],
  };
}
