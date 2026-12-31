import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { type KanbanCard } from '@corelog/core';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { BoardCalendar } from './board-calendar';

const card = (id: string, overrides: Partial<KanbanCard> = {}): KanbanCard => ({
  id,
  listId: 'a',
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
  ...overrides,
});

const BOARD_CARDS: readonly KanbanCard[] = [
  card('Entregar informe', { dueDate: '2026-06-20' }),
  card('Revisar contrato', { dueDate: '2026-06-01' }),
  card('Sin fecha'),
];

@Component({
  imports: [BoardCalendar],
  template: `<app-board-calendar [cards]="cards()" (opened)="opened.push($event)" />`,
})
class Host {
  readonly cards = signal<readonly KanbanCard[]>(BOARD_CARDS);
  readonly opened: string[] = [];
}

describe('BoardCalendar', () => {
  let fixture: ComponentFixture<Host>;

  const element = (): HTMLElement => fixture.nativeElement as HTMLElement;

  const title = (): string =>
    element().querySelector('.board-calendar__title')?.textContent?.trim() ?? '';

  const buttons = (): HTMLButtonElement[] =>
    Array.from(element().querySelectorAll<HTMLButtonElement>('button'));

  const navigation = (ariaLabel: string): HTMLButtonElement => {
    const found = buttons().find((button) => button.getAttribute('aria-label') === ariaLabel);
    if (!found) throw new Error(`No button named ${ariaLabel}`);
    return found;
  };

  const withText = (text: string): HTMLButtonElement | undefined =>
    buttons().find((button) => button.textContent?.trim() === text);

  /** The day cell of a calendar day, found by its `time` element. */
  const dayCell = (iso: string): HTMLElement | null =>
    element().querySelector<HTMLElement>(`time[datetime="${iso}"]`)?.parentElement ?? null;

  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 5, 15, 12));
    TestBed.configureTestingModule({ imports: [Host] });
    fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
  });

  afterEach(() => {
    vi.useRealTimers();
    TestBed.resetTestingModule();
  });

  it('shows the current month with each card on its due day', () => {
    expect(title()).toBe('Junio 2026');
    expect(dayCell('2026-06-20')?.textContent).toContain('Entregar informe');
    expect(dayCell('2026-06-15')?.classList.contains('board-calendar__day--today')).toBe(true);
  });

  it('moves month by month, and Hoy returns to the current month', () => {
    navigation('Mes siguiente').click();
    fixture.detectChanges();
    expect(title()).toBe('Julio 2026');
    expect(dayCell('2026-06-20')).toBeNull();

    navigation('Mes anterior').click();
    navigation('Mes anterior').click();
    fixture.detectChanges();
    expect(title()).toBe('Mayo 2026');

    withText('Hoy')!.click();
    fixture.detectChanges();
    expect(title()).toBe('Junio 2026');
    expect(dayCell('2026-06-20')?.textContent).toContain('Entregar informe');
  });

  it('marks an overdue card that is not done', () => {
    const overdue = withText('Revisar contrato');
    expect(overdue?.classList.contains('board-calendar__card--overdue')).toBe(true);
    const future = withText('Entregar informe');
    expect(future?.classList.contains('board-calendar__card--overdue')).toBe(false);
  });

  it('counts the cards without a due date below the grid', () => {
    expect(element().textContent).toContain('1 tarjeta sin fecha límite.');
  });

  it('opens a card when it is clicked, and does not change it', () => {
    withText('Entregar informe')!.click();
    expect(fixture.componentInstance.opened).toEqual(['Entregar informe']);
  });

  it('says so when the board has no cards to show', () => {
    fixture.componentInstance.cards.set([]);
    fixture.detectChanges();
    expect(element().textContent).toContain('No hay tarjetas que mostrar.');
  });
});
