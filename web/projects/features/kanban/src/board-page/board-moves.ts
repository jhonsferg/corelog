import { type KanbanList } from '@corelog/core';

/** The server places an item after another one; this is the one before `index`, or null for first. */
export function afterIdAt(items: readonly { readonly id: string }[], index: number): string | null {
  return index > 0 ? (items[index - 1]?.id ?? null) : null;
}

export function moveList<T>(lists: readonly T[], from: number, to: number): T[] {
  const result = [...lists];
  result.splice(to, 0, ...result.splice(from, 1));
  return result;
}

/** The lists with the card taken out of where it was and put at `index` of the target list. */
export function moveCard(
  lists: readonly KanbanList[],
  cardId: string,
  targetId: string,
  index: number,
): KanbanList[] {
  const card = lists.flatMap((list) => list.cards).find((c) => c.id === cardId);
  if (!card) return [...lists];
  return lists.map((list) => {
    const cards = list.cards.filter((c) => c.id !== cardId);
    if (list.id === targetId) cards.splice(index, 0, { ...card, listId: targetId });
    return { ...list, cards };
  });
}
