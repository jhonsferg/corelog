import type { ProjectMemberRole } from '../models';

// Mirror of the backend authorization policy. When the backend rule changes, this table must change in the
// same commit; the specs pin the expected matrix.

export type ProjectPermission =
  | 'view_project'
  | 'edit_project'
  | 'delete_project'
  | 'manage_members'
  | 'create_issue'
  | 'edit_issue'
  | 'comment'
  | 'watch_issue'
  | 'move_cards'
  | 'manage_board'
  | 'manage_workflow'
  | 'manage_sprint';

/** Effective role of a person inside a project: global administrator, member with a role, or none. */
export type EffectiveProjectRole = 'admin' | ProjectMemberRole | null;

export interface PermissionDefinition {
  key: ProjectPermission;
  label: string;
  description: string;
  /** Member roles that hold the permission. The global administrator always holds it. */
  memberRoles: ProjectMemberRole[];
}

const ALL: ProjectMemberRole[] = ['lead', 'contributor', 'viewer'];
const EDITORS: ProjectMemberRole[] = ['lead', 'contributor'];
const LEAD: ProjectMemberRole[] = ['lead'];

export const projectPermissions: PermissionDefinition[] = [
  {
    key: 'view_project',
    label: 'View the project',
    description: 'Read data, board, backlog and sprints.',
    memberRoles: ALL,
  },
  {
    key: 'watch_issue',
    label: 'Follow issues',
    description: 'Receive notices about the project issues.',
    memberRoles: ALL,
  },
  {
    key: 'comment',
    label: 'Comment',
    description: 'Write comments on issues.',
    memberRoles: EDITORS,
  },
  {
    key: 'create_issue',
    label: 'Create issues',
    description: 'Add new issues to the project.',
    memberRoles: EDITORS,
  },
  {
    key: 'edit_issue',
    label: 'Edit issues',
    description: 'Change fields, status and assignee.',
    memberRoles: EDITORS,
  },
  {
    key: 'move_cards',
    label: 'Move cards and backlog',
    description: 'Reorder the board and the backlog.',
    memberRoles: EDITORS,
  },
  {
    key: 'manage_sprint',
    label: 'Plan sprints',
    description: 'Create, start and close sprints.',
    memberRoles: LEAD,
  },
  {
    key: 'manage_board',
    label: 'Manage boards',
    description: 'Edit columns and WIP limits.',
    memberRoles: LEAD,
  },
  {
    key: 'manage_workflow',
    label: 'Manage the status workflow',
    description: 'Define the allowed transitions.',
    memberRoles: LEAD,
  },
  {
    key: 'edit_project',
    label: 'Edit the project',
    description: 'Change name, description and visibility.',
    memberRoles: LEAD,
  },
  {
    key: 'manage_members',
    label: 'Manage members',
    description: 'Add, remove and change member roles.',
    memberRoles: LEAD,
  },
  {
    key: 'delete_project',
    label: 'Delete the project',
    description: 'Only the global administrator can delete it.',
    memberRoles: [],
  },
];

/** Whether an effective role holds a permission. The global administrator holds all of them. */
export function hasProjectPermission(
  role: EffectiveProjectRole,
  permission: ProjectPermission,
): boolean {
  if (role === 'admin') return true;
  if (role === null) return false;
  const definition = projectPermissions.find((item) => item.key === permission);
  return definition ? definition.memberRoles.includes(role) : false;
}

/** Effective role from the global role and the project membership. */
export function effectiveProjectRole(
  globalRole: string | undefined,
  userId: string | undefined,
  members: { userId: string; role: ProjectMemberRole }[],
): EffectiveProjectRole {
  if (globalRole === 'admin') return 'admin';
  if (!userId) return null;
  return members.find((member) => member.userId === userId)?.role ?? null;
}
