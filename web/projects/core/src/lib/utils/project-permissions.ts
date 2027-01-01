import type { ProjectMemberRole } from '../models';
import { defineMessages } from '../i18n/language.service';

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

export interface PermissionTexts {
  readonly label: string;
  readonly description: string;
}

/** Labels and descriptions of every project permission, by key. */
export const PROJECT_PERMISSION_MESSAGES = defineMessages<
  Readonly<Record<ProjectPermission, PermissionTexts>>
>(
  {
    view_project: {
      label: 'Ver el proyecto',
      description: 'Consultar datos, tablero, backlog y sprints.',
    },
    watch_issue: {
      label: 'Seguir incidencias',
      description: 'Recibir avisos de las incidencias del proyecto.',
    },
    comment: {
      label: 'Comentar',
      description: 'Escribir comentarios en las incidencias.',
    },
    create_issue: {
      label: 'Crear incidencias',
      description: 'Dar de alta incidencias nuevas en el proyecto.',
    },
    edit_issue: {
      label: 'Editar incidencias',
      description: 'Cambiar campos, estado y responsable.',
    },
    move_cards: {
      label: 'Mover tarjetas y backlog',
      description: 'Reordenar el tablero y el backlog.',
    },
    manage_sprint: {
      label: 'Planificar sprints',
      description: 'Crear, iniciar y cerrar sprints.',
    },
    manage_board: {
      label: 'Gestionar tableros',
      description: 'Editar columnas y límites WIP.',
    },
    manage_workflow: {
      label: 'Gestionar flujo de estados',
      description: 'Definir las transiciones permitidas.',
    },
    edit_project: {
      label: 'Editar el proyecto',
      description: 'Cambiar nombre, descripción y visibilidad.',
    },
    manage_members: {
      label: 'Gestionar miembros',
      description: 'Agregar, quitar y cambiar roles de miembros.',
    },
    delete_project: {
      label: 'Eliminar el proyecto',
      description: 'Solo el administrador global puede eliminarlo.',
    },
  },
  {
    view_project: {
      label: 'View the project',
      description: 'Read data, board, backlog and sprints.',
    },
    watch_issue: {
      label: 'Follow issues',
      description: "Receive notices about the project's issues.",
    },
    comment: {
      label: 'Comment',
      description: 'Write comments on issues.',
    },
    create_issue: {
      label: 'Create issues',
      description: 'Add new issues to the project.',
    },
    edit_issue: {
      label: 'Edit issues',
      description: 'Change fields, status and assignee.',
    },
    move_cards: {
      label: 'Move cards and backlog',
      description: 'Reorder the board and the backlog.',
    },
    manage_sprint: {
      label: 'Plan sprints',
      description: 'Create, start and close sprints.',
    },
    manage_board: {
      label: 'Manage boards',
      description: 'Edit columns and WIP limits.',
    },
    manage_workflow: {
      label: 'Manage the status flow',
      description: 'Define the allowed transitions.',
    },
    edit_project: {
      label: 'Edit the project',
      description: 'Change name, description and visibility.',
    },
    manage_members: {
      label: 'Manage members',
      description: 'Add, remove and change member roles.',
    },
    delete_project: {
      label: 'Delete the project',
      description: 'Only the global administrator can delete it.',
    },
  },
);

const ALL: ProjectMemberRole[] = ['lead', 'contributor', 'viewer'];
const EDITORS: ProjectMemberRole[] = ['lead', 'contributor'];
const LEAD: ProjectMemberRole[] = ['lead'];

/** Member roles that hold each permission. The global administrator always holds it. */
const MEMBER_ROLES: Readonly<Record<ProjectPermission, ProjectMemberRole[]>> = {
  view_project: ALL,
  watch_issue: ALL,
  comment: EDITORS,
  create_issue: EDITORS,
  edit_issue: EDITORS,
  move_cards: EDITORS,
  manage_sprint: LEAD,
  manage_board: LEAD,
  manage_workflow: LEAD,
  edit_project: LEAD,
  manage_members: LEAD,
  delete_project: [],
};

const PERMISSION_ORDER: readonly ProjectPermission[] = [
  'view_project',
  'watch_issue',
  'comment',
  'create_issue',
  'edit_issue',
  'move_cards',
  'manage_sprint',
  'manage_board',
  'manage_workflow',
  'edit_project',
  'manage_members',
  'delete_project',
];

/** Permission definitions with the labels of the given texts. Spanish by default. */
export function projectPermissionsIn(
  texts: Readonly<Record<ProjectPermission, PermissionTexts>> = PROJECT_PERMISSION_MESSAGES.es,
): PermissionDefinition[] {
  return PERMISSION_ORDER.map((key) => ({
    key,
    label: texts[key].label,
    description: texts[key].description,
    memberRoles: [...MEMBER_ROLES[key]],
  }));
}

export const projectPermissions: PermissionDefinition[] = projectPermissionsIn();

/** Whether an effective role holds a permission. The global administrator holds all of them. */
export function hasProjectPermission(
  role: EffectiveProjectRole,
  permission: ProjectPermission,
): boolean {
  if (role === 'admin') return true;
  if (role === null) return false;
  return MEMBER_ROLES[permission].includes(role);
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
