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
}

export interface KanbanList {
  readonly id: string;
  readonly name: string;
  readonly archived: boolean;
  readonly cards: readonly KanbanCard[];
}

export interface KanbanBoardContent extends KanbanBoard {
  readonly lists: readonly KanbanList[];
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
