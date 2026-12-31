/** Role on a board, from the weakest to the strongest: viewer, commenter, editor, owner. */
export type KanbanRole = 'owner' | 'editor' | 'commenter' | 'viewer';
/** Role a team gets on a board. A team is never an owner. */
export type KanbanTeamRole = Exclude<KanbanRole, 'owner'>;
export type KanbanVisibility = 'org' | 'private';

/** Whether a role may comment on the cards of a board (commenters and above). */
export function canComment(role: KanbanRole): boolean {
  return role !== 'viewer';
}

/** Whether a role may change the content of a board (editors and owners). */
export function canEdit(role: KanbanRole): boolean {
  return role === 'editor' || role === 'owner';
}
export type KanbanBackground =
  'green' | 'yellow' | 'orange' | 'red' | 'purple' | 'blue' | 'sky' | 'lime' | 'pink' | 'black';

export interface KanbanBoard {
  readonly id: string;
  readonly organizationId: string;
  readonly name: string;
  readonly description: string;
  readonly visibility: KanbanVisibility;
  readonly background: KanbanBackground;
  /** Role of the signed-in user on this board. */
  readonly role: KanbanRole;
  readonly archived: boolean;
  readonly version: number;
}

export interface KanbanCard {
  readonly id: string;
  readonly listId: string;
  readonly title: string;
  readonly description: string;
  readonly archived: boolean;
  readonly version: number;
  /** Calendar day, yyyy-MM-dd. */
  readonly dueDate: string | null;
  readonly done: boolean;
  readonly labelIds: readonly string[];
  readonly assigneeIds: readonly string[];
  readonly tasks: number;
  readonly tasksDone: number;
  readonly commentCount: number;
  /** Number of attachments on the card. */
  readonly files: number;
}

export interface KanbanAttachment {
  readonly id: string;
  readonly fileName: string;
  readonly contentType: string;
  readonly size: number;
  readonly createdAt: string;
}

export interface KanbanActivity {
  readonly id: string;
  /** Card the entry belongs to; null for board-level entries. */
  readonly cardId: string | null;
  readonly actorName: string;
  readonly action: string;
  readonly detail: string;
  readonly createdAt: string;
}

export interface KanbanTemplate {
  readonly key: string;
  readonly name: string;
  readonly description: string;
  readonly lists: readonly string[];
}

export interface KanbanLabel {
  readonly id: string;
  readonly name: string;
  readonly color: KanbanBackground;
}

export interface KanbanChecklistItem {
  readonly id: string;
  readonly text: string;
  readonly done: boolean;
}

export interface KanbanChecklist {
  readonly id: string;
  readonly title: string;
  readonly items: readonly KanbanChecklistItem[];
}

export interface KanbanComment {
  readonly id: string;
  readonly authorId: string | null;
  readonly authorName: string;
  readonly body: string;
  readonly createdAt: string;
}

export interface KanbanCardDetail extends KanbanCard {
  readonly checklists: readonly KanbanChecklist[];
  readonly comments: readonly KanbanComment[];
  readonly attachments: readonly KanbanAttachment[];
}

export interface KanbanList {
  readonly id: string;
  readonly name: string;
  readonly archived: boolean;
  readonly cards: readonly KanbanCard[];
}

export interface KanbanBoardContent extends KanbanBoard {
  readonly lists: readonly KanbanList[];
  readonly labels: readonly KanbanLabel[];
}

export interface KanbanMember {
  readonly userId: string;
  readonly name: string;
  readonly role: KanbanRole;
}

/** A team of the organization that has a role on the board. */
export interface KanbanTeam {
  readonly teamId: string;
  readonly name: string;
  readonly role: KanbanTeamRole;
  /** Active members of the team. */
  readonly memberCount: number;
}

export interface KanbanBoardInput {
  readonly name: string;
  readonly description: string;
  readonly visibility: KanbanVisibility;
  readonly background: KanbanBackground;
}

/** Board creation; `template` is the key of a built-in layout (see KanbanTemplate). */
export interface KanbanBoardCreateInput extends KanbanBoardInput {
  readonly template?: string;
}
