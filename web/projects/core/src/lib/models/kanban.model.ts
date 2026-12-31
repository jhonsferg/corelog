export type KanbanRole = 'owner' | 'editor' | 'viewer';
export type KanbanVisibility = 'org' | 'private';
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

export interface KanbanBoardInput {
  readonly name: string;
  readonly description: string;
  readonly visibility: KanbanVisibility;
  readonly background: KanbanBackground;
}
