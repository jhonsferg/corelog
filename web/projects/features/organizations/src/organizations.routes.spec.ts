import { Route } from '@angular/router';
import { describe, expect, it } from 'vitest';

import { ONBOARDING_ROUTES, ORG_ADMIN_ROUTES } from './organizations.routes';
import { OnboardingPage } from './onboarding/onboarding-page';
import { ROUTE_TITLE_MESSAGES } from './route-titles.messages';
import { OrgCatalogsPage } from './catalogs/org-catalogs-page';
import { OrgCustomFieldsPage } from './custom-fields/org-custom-fields-page';
import { OrgStatusesPage } from './statuses/org-statuses-page';
import { OrgInvitationsPage } from './invitations/org-invitations-page';
import { OrgLegalPage } from './legal/org-legal-page';
import { OrgMembersPage } from './members/org-members-page';
import { OrgSettingsPage } from './settings/org-settings-page';

async function loaded(route: Route): Promise<unknown> {
  return route.loadComponent?.();
}

describe('ORG_ADMIN_ROUTES', () => {
  it('mounts settings, members, catalogs and invitations with localized titles', () => {
    expect(ORG_ADMIN_ROUTES.map((route) => route.path)).toEqual([
      'settings',
      'members',
      'catalogs',
      'custom-fields',
      'statuses',
      'invitations',
      'legal',
    ]);
    // Titles are resolved in the current language when the route is entered; the Spanish texts are checked here.
    expect(ORG_ADMIN_ROUTES.map((route) => typeof route.title)).toEqual(Array(7).fill('function'));
    expect(ROUTE_TITLE_MESSAGES.es).toMatchObject({
      settings: 'Configuración de la organización',
      members: 'Miembros',
      catalogs: 'Tipos, prioridades y resoluciones',
      customFields: 'Campos personalizados',
      statuses: 'Estados de incidencias',
      invitations: 'Invitaciones',
      legal: 'Documentos legales',
    });
  });

  it('lazy-loads each page component', async () => {
    expect(await loaded(ORG_ADMIN_ROUTES[0])).toBe(OrgSettingsPage);
    expect(await loaded(ORG_ADMIN_ROUTES[1])).toBe(OrgMembersPage);
    expect(await loaded(ORG_ADMIN_ROUTES[2])).toBe(OrgCatalogsPage);
    expect(await loaded(ORG_ADMIN_ROUTES[3])).toBe(OrgCustomFieldsPage);
    expect(await loaded(ORG_ADMIN_ROUTES[4])).toBe(OrgStatusesPage);
    expect(await loaded(ORG_ADMIN_ROUTES[5])).toBe(OrgInvitationsPage);
    expect(await loaded(ORG_ADMIN_ROUTES[6])).toBe(OrgLegalPage);
  });

  it('limits the legal documents page to platform admins', () => {
    expect(ORG_ADMIN_ROUTES[6].canActivate).toHaveLength(1);
  });

  it('guards unsaved settings edits on leave', () => {
    expect(ORG_ADMIN_ROUTES[0].canDeactivate).toHaveLength(1);
  });
});

describe('ONBOARDING_ROUTES', () => {
  it('serves the wizard at the empty path, lazy-loaded', async () => {
    expect(ONBOARDING_ROUTES[0].path).toBe('');
    expect(ONBOARDING_ROUTES[0].pathMatch).toBe('full');
    expect(typeof ONBOARDING_ROUTES[0].title).toBe('function');
    expect(ROUTE_TITLE_MESSAGES.es.onboarding).toBe('Asistente de alta');
    expect(await loaded(ONBOARDING_ROUTES[0])).toBe(OnboardingPage);
  });
});
