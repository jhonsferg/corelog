import { type KanbanList } from '@corelog/core';

import { afterIdAt, moveCard, moveList } from './board-moves';

const card = (id: string, listId: string) => ({
  id,
  listId,
  title: id,
  description: '',
  archived: false,
  version: 1,
  dueDate: null,
  done: false,
  labelIds: [],
  assigneeIds: [],
  tasks: 0,
  tasksDone: 0,
  commentCount: 0,
  files: 0,
});

const lists: KanbanList[] = [
  { id: 'a', name: 'A', archived: false, cards: [card('1', 'a'), card('2', 'a')] },
  { id: 'b', name: 'B', archived: false, cards: [card('3', 'b')] },
];

const ids = (result: KanbanList[]) => result.map((list) => list.cards.map((c) => c.id).join(''));

describe('board moves', () => {
  it('moves a card to another list at the given place', () => {
    const result = moveCard(lists, '1', 'b', 1);
    expect(ids(result)).toEqual(['2', '31']);
    expect(result[1].cards[1].listId).toBe('b');
  });

  it('reorders a card inside its list', () => {
    expect(ids(moveCard(lists, '1', 'a', 1))).toEqual(['21', '3']);
  });

  it('leaves the lists as they are for an unknown card', () => {
    expect(ids(moveCard(lists, 'x', 'b', 0))).toEqual(['12', '3']);
  });

  it('reorders lists and names the item before a place', () => {
    const moved = moveList(lists, 1, 0);
    expect(moved.map((list) => list.id)).toEqual(['b', 'a']);
    expect(afterIdAt(moved, 0)).toBeNull();
    expect(afterIdAt(moved, 1)).toBe('b');
  });
});
