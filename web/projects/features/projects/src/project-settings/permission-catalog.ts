import {
  PERMISSION_CATALOG_MESSAGES,
  PermissionCatalogCopy,
} from './permission-catalog.messages';

/** Copy of one permission of the catalog. */
export interface PermissionCopy {
  readonly label: string;
  readonly description: string;
}

export interface PermissionGroup {
  readonly key: string;
  readonly permissions: readonly string[];
}

/** Permission groups in the order the matrix lists them. The keys are the permission names of the API. */
export const PERMISSION_GROUPS: readonly PermissionGroup[] = [
  {
    key: 'project',
    permissions: [
      'browse_project',
      'view_reports',
      'export_issues',
      'edit_project',
      'manage_members',
      'delete_project',
    ],
  },
  {
    key: 'issues',
    permissions: [
      'create_issue',
      'edit_issue',
      'edit_own_issue',
      'delete_issue',
      'assign_issue',
      'transition_issue',
      'link_issue',
      'bulk_change',
    ],
  },
  {
    key: 'comments',
    permissions: [
      'comment_issue',
      'edit_own_comment',
      'delete_own_comment',
      'manage_comments',
      'add_attachment',
      'delete_own_attachment',
      'manage_attachments',
    ],
  },
  {
    key: 'follow',
    permissions: ['watch_issue', 'vote_issue', 'log_work', 'manage_worklogs'],
  },
  {
    key: 'planning',
    permissions: [
      'move_cards',
      'manage_board',
      'manage_sprints',
      'manage_versions',
      'manage_components',
      'manage_workflow',
      'manage_automation',
    ],
  },
];

/** Copy of a permission; an unknown one shows its API name so a newer server never hides a row. */
export function permissionCopy(
  permission: string,
  copy: PermissionCatalogCopy = PERMISSION_CATALOG_MESSAGES.es,
): PermissionCopy {
  return Object.hasOwn(copy.copy, permission)
    ? copy.copy[permission as keyof PermissionCatalogCopy['copy']]
    : { label: permission, description: '' };
}

/** A group of the matrix with the permissions the scheme actually lists. */
export interface PermissionRowGroup {
  readonly key: string;
  readonly label: string;
  readonly permissions: readonly string[];
}

/**
 * Groups the permissions of a scheme for display. Permissions of the catalog keep the catalog order;
 * those the catalog does not know go last, in their own group.
 */
export function groupPermissions(
  available: readonly string[],
  copy: PermissionCatalogCopy = PERMISSION_CATALOG_MESSAGES.es,
): PermissionRowGroup[] {
  const present = new Set(available);
  const known = new Set(PERMISSION_GROUPS.flatMap((group) => group.permissions));
  const groups: PermissionRowGroup[] = PERMISSION_GROUPS.map((group) => ({
    key: group.key,
    label: copy.groups[group.key as keyof PermissionCatalogCopy['groups']],
    permissions: group.permissions.filter((permission) => present.has(permission)),
  })).filter((group) => group.permissions.length > 0);
  const others = available.filter((permission) => !known.has(permission));
  if (others.length > 0) {
    groups.push({ key: 'other', label: copy.other, permissions: others });
  }
  return groups;
}
