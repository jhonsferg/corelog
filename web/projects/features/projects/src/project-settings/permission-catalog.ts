/** Copy of one permission of the catalog. */
export interface PermissionCopy {
  readonly label: string;
  readonly description: string;
}

export interface PermissionGroup {
  readonly key: string;
  readonly label: string;
  readonly permissions: readonly string[];
}

/** Permission groups in the order the matrix lists them. The keys are the permission names of the API. */
export const PERMISSION_GROUPS: readonly PermissionGroup[] = [
  {
    key: 'project',
    label: 'Project',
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
    label: 'Issues',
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
    label: 'Comments and attachments',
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
    label: 'Tracking and time',
    permissions: ['watch_issue', 'vote_issue', 'log_work', 'manage_worklogs'],
  },
  {
    key: 'planning',
    label: 'Board and planning',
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

export const OTHER_GROUP_LABEL = 'Other permissions';

const COPY: Readonly<Record<string, PermissionCopy>> = {
  browse_project: {
    label: 'View the project',
    description: 'Open the project and see its issues.',
  },
  view_reports: {
    label: 'View reports',
    description: 'Look at the reports and metrics of the project.',
  },
  export_issues: {
    label: 'Export issues',
    description: 'Download the issues in a file.',
  },
  edit_project: {
    label: 'Edit the project',
    description: 'Change name, description, appearance and permissions, and archive the project.',
  },
  manage_members: {
    label: 'Manage people',
    description: 'Add and remove people and teams, and change their roles.',
  },
  delete_project: {
    label: 'Delete the project',
    description: 'Delete the project permanently.',
  },
  create_issue: { label: 'Create issues', description: 'Register new issues.' },
  edit_issue: {
    label: 'Edit issues',
    description: 'Change the fields of any issue.',
  },
  edit_own_issue: {
    label: 'Edit own',
    description: 'Edit the issues the person created.',
  },
  delete_issue: { label: 'Delete issues', description: 'Delete issues of the project.' },
  assign_issue: {
    label: 'Assign issues',
    description: 'Choose who takes care of an issue.',
  },
  transition_issue: {
    label: 'Change status',
    description: 'Move an issue through the workflow.',
  },
  link_issue: {
    label: 'Link issues',
    description: 'Relate one issue to another.',
  },
  bulk_change: { label: 'Bulk changes', description: 'Edit several issues at once.' },
  comment_issue: { label: 'Comment', description: 'Write comments on issues.' },
  edit_own_comment: {
    label: 'Edit own comments',
    description: 'Correct their own comments.',
  },
  delete_own_comment: {
    label: 'Delete own comments',
    description: 'Delete their own comments.',
  },
  manage_comments: {
    label: 'Moderate comments',
    description: 'Edit or delete the comments of other people.',
  },
  add_attachment: { label: 'Attach files', description: 'Upload files to issues.' },
  delete_own_attachment: {
    label: 'Delete own attachments',
    description: 'Remove the files the person uploaded.',
  },
  manage_attachments: {
    label: 'Manage attachments',
    description: 'Remove the files other people uploaded.',
  },
  watch_issue: { label: 'Follow issues', description: 'Receive notices of an issue.' },
  vote_issue: { label: 'Vote for issues', description: 'Mark the issues that matter.' },
  log_work: {
    label: 'Log time',
    description: 'Record the time worked on an issue.',
  },
  manage_worklogs: {
    label: 'Manage time entries',
    description: 'Edit or delete the time logged by other people.',
  },
  move_cards: { label: 'Move cards', description: 'Reorder the board and the backlog.' },
  manage_board: {
    label: 'Configure the board',
    description: 'Edit columns and work-in-progress limits.',
  },
  manage_sprints: { label: 'Plan sprints', description: 'Create, start and close sprints.' },
  manage_versions: { label: 'Manage versions', description: 'Create and release versions.' },
  manage_components: {
    label: 'Manage components',
    description: 'Create and edit the project components.',
  },
  manage_workflow: {
    label: 'Manage the workflow',
    description: 'Define the allowed statuses and transitions.',
  },
  manage_automation: {
    label: 'Manage automations',
    description: 'Create and edit automatic rules.',
  },
};

/** Copy of a permission; an unknown one shows its API name so a newer server never hides a row. */
export function permissionCopy(permission: string): PermissionCopy {
  return COPY[permission] ?? { label: permission, description: '' };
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
export function groupPermissions(available: readonly string[]): PermissionRowGroup[] {
  const present = new Set(available);
  const known = new Set(PERMISSION_GROUPS.flatMap((group) => group.permissions));
  const groups: PermissionRowGroup[] = PERMISSION_GROUPS.map((group) => ({
    key: group.key,
    label: group.label,
    permissions: group.permissions.filter((permission) => present.has(permission)),
  })).filter((group) => group.permissions.length > 0);
  const others = available.filter((permission) => !known.has(permission));
  if (others.length > 0) {
    groups.push({ key: 'other', label: OTHER_GROUP_LABEL, permissions: others });
  }
  return groups;
}
