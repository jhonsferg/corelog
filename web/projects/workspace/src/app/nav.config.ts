import type { ShellNavConfig } from '@corelog/ui/app-shell';

/**
 * Navigation of the workspace shell. Paths inside the workspace are router paths. The organization
 * administration lives in the admin app, so its entries are absolute paths handed over to that app.
 */
export const WORKSPACE_NAV: ShellNavConfig = {
  menus: [
    { key: 'projects', label: 'Projects', path: '/projects' },
    { key: 'filters', label: 'Filters', path: '/issues' },
    {
      key: 'dashboards',
      label: 'Dashboards',
      path: '/dashboard',
      extras: [
        { key: 'calendar', label: 'Calendar', path: '/calendar' },
        { key: 'all-dashboards', label: 'All dashboards', path: '/dashboards' },
        { key: 'notes', label: 'My notes', path: '/notes' },
        { key: 'timesheet', label: 'My timesheet', path: '/timesheet' },
      ],
    },
    {
      key: 'teams',
      label: 'Teams',
      path: '/teams',
      extras: [{ key: 'people', label: 'View people', path: '/people' }],
    },
  ],
  sidebars: {
    // The project sidebar is built by the shell from the project in view (template and permissions), so no static items.
    project: [],
    'org-admin': [
      {
        key: 'org-settings',
        label: 'Settings',
        path: '/admin/organization/settings',
        external: true,
        icon: 'settings',
        permission: 'org.admin',
      },
      {
        key: 'org-members',
        label: 'Members',
        path: '/admin/organization/members',
        external: true,
        icon: 'members',
        permission: 'org.admin',
      },
      {
        key: 'org-invitations',
        label: 'Invitations',
        path: '/admin/organization/invitations',
        external: true,
        icon: 'invitations',
        permission: 'org.admin',
      },
      {
        key: 'org-audit',
        label: 'Audit',
        path: '/admin/organization/audit',
        external: true,
        icon: 'security',
        permission: 'org.admin',
      },
      {
        key: 'org-legal',
        label: 'Legal documents',
        path: '/admin/organization/legal',
        icon: 'security',
        permission: 'platform.admin',
      },
    ],
    profile: [
      { key: 'profile', label: 'General', path: '/profile', icon: 'profile', exact: true },
      { key: 'security', label: 'Security', path: '/profile/security', icon: 'security' },
      {
        key: 'notifications',
        label: 'Notifications',
        path: '/profile/notifications',
        icon: 'bell',
      },
      { key: 'appearance', label: 'Appearance', path: '/profile/appearance', icon: 'appearance' },
      { key: 'tokens', label: 'Access tokens', path: '/profile/tokens', icon: 'security' },
      { key: 'privacy', label: 'Privacy', path: '/profile/privacy', icon: 'security' },
    ],
  },
  sidebarTitles: {
    project: 'Project',
    'org-admin': 'Organization',
    profile: 'My account',
  },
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
