import { DEFAULT_SHELL_BRAND, type ShellBrand, type ShellNavConfig } from '@corelog/ui/app-shell';

/**
 * Navigation of the admin shell. Organization administration is local; the work pages (projects,
 * issues, dashboards, teams, people and the profile) live in the workspace app, so their entries are
 * absolute paths handed over to that app.
 */
export const ADMIN_NAV: ShellNavConfig = {
  menus: [
    {
      key: 'projects',
      label: 'Projects',
      path: '/workspace/projects',
      external: true,
      linkBase: '/workspace',
    },
    {
      key: 'filters',
      label: 'Filters',
      path: '/workspace/issues',
      external: true,
      linkBase: '/workspace',
    },
    {
      key: 'dashboards',
      label: 'Dashboards',
      path: '/workspace/dashboard',
      external: true,
      linkBase: '/workspace',
    },
    {
      key: 'teams',
      label: 'Teams',
      path: '/workspace/teams',
      external: true,
      linkBase: '/workspace',
      extras: [{ key: 'people', label: 'View people', path: '/workspace/people', external: true }],
    },
  ],
  sidebars: {
    // The project sidebar is built by the shell from the project in view (template and permissions), so no static items.
    project: [],
    'org-admin': [
      {
        key: 'org-overview',
        label: 'Summary',
        path: '/organization/overview',
        icon: 'dashboard',
        permission: 'org.admin',
      },
      {
        key: 'org-settings',
        label: 'Settings',
        path: '/organization/settings',
        icon: 'settings',
        permission: 'org.admin',
      },
      {
        key: 'org-members',
        label: 'Members',
        path: '/organization/members',
        icon: 'members',
        permission: 'org.admin',
      },
      {
        key: 'org-catalogs',
        label: 'Issues',
        path: '/organization/catalogs',
        icon: 'issue',
        permission: 'org.admin',
      },
      {
        key: 'org-custom-fields',
        label: 'Fields',
        path: '/organization/custom-fields',
        icon: 'issue',
        permission: 'org.admin',
      },
      {
        key: 'org-statuses',
        label: 'Statuses',
        path: '/organization/statuses',
        icon: 'workflow',
        permission: 'org.admin',
      },
      {
        key: 'org-invitations',
        label: 'Invitations',
        path: '/organization/invitations',
        icon: 'invitations',
        permission: 'org.admin',
      },
      {
        key: 'org-notifications',
        label: 'Notifications',
        path: '/organization/notifications',
        icon: 'bell',
        permission: 'org.admin',
      },
      {
        key: 'org-audit',
        label: 'Audit',
        path: '/organization/audit',
        icon: 'security',
        permission: 'org.admin',
      },
      {
        key: 'org-platform-audit',
        label: 'Platform audit',
        path: '/organization/platform-audit',
        icon: 'security',
        permission: 'platform.admin',
      },
      {
        key: 'org-webhooks',
        label: 'Webhooks',
        path: '/organization/webhooks',
        icon: 'workflow',
        permission: 'org.admin',
      },
      {
        key: 'org-legal',
        label: 'Legal documents',
        path: '/organization/legal',
        icon: 'security',
        permission: 'platform.admin',
      },
      {
        key: 'org-email-outbox',
        label: 'Mail queue',
        path: '/organization/email-outbox',
        icon: 'invitations',
        permission: 'platform.admin',
      },
      {
        key: 'org-jobs',
        label: 'Scheduled jobs',
        path: '/organization/jobs',
        icon: 'workflow',
        permission: 'platform.admin',
      },
    ],
    profile: [
      {
        key: 'profile',
        label: 'General',
        path: '/workspace/profile',
        external: true,
        icon: 'profile',
        exact: true,
      },
      {
        key: 'security',
        label: 'Security',
        path: '/workspace/profile/security',
        external: true,
        icon: 'security',
      },
      {
        key: 'notifications',
        label: 'Notifications',
        path: '/workspace/profile/notifications',
        external: true,
        icon: 'bell',
      },
      {
        key: 'appearance',
        label: 'Appearance',
        path: '/workspace/profile/appearance',
        external: true,
        icon: 'appearance',
      },
      {
        key: 'tokens',
        label: 'Access tokens',
        path: '/workspace/profile/tokens',
        external: true,
        icon: 'security',
      },
      {
        key: 'privacy',
        label: 'Privacy',
        path: '/workspace/profile/privacy',
        external: true,
        icon: 'security',
      },
    ],
  },
  sidebarTitles: {
    project: 'Project',
    'org-admin': 'Organization',
    profile: 'My account',
  },
};

/** Logo of the admin shell links to the workspace home. */
export const ADMIN_BRAND: ShellBrand = {
  ...DEFAULT_SHELL_BRAND,
  homePath: '/workspace/issues',
  external: true,
};

/**
 * Addresses of the help menu. An entry is listed only when its address is set; set them when the
 * documentation, release notes and support pages exist.
 */
export const HELP_LINKS: {
  readonly docsUrl: string | null;
  readonly whatsNewUrl: string | null;
  readonly supportUrl: string | null;
} = { docsUrl: null, whatsNewUrl: null, supportUrl: null };
