import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { KanbanApiService, KanbanChecklist, NotificationService } from '@corelog/core';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CardChecklists } from './card-checklists';

const shopping: KanbanChecklist = {
  id: 'k1',
  title: 'Compra',
  items: [
    { id: 'i1', text: 'Pan', done: false },
    { id: 'i2', text: 'Leche', done: true },
  ],
};

@Component({
  imports: [CardChecklists],
  template: `<app-card-checklists
    [cardId]="'c1'"
    [checklists]="checklists()"
    [editable]="editable()"
    (changed)="changed = changed + 1"
  />`,
})
class Host {
  readonly checklists = signal<readonly KanbanChecklist[]>([shopping]);
  readonly editable = signal(true);
  changed = 0;
}

describe('CardChecklists', () => {
  let deleteChecklist: ReturnType<typeof vi.fn>;
  let fixture: ComponentFixture<Host>;
  let el: HTMLElement;

  function deleteButton(title: string): HTMLButtonElement {
    return el.querySelector<HTMLButtonElement>(`button[aria-label="Eliminar la lista ${title}"]`)!;
  }

  function dialogButton(name: string): HTMLButtonElement | undefined {
    return Array.from(document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button')).find(
      (button) => button.textContent?.trim() === name,
    );
  }

  beforeEach(() => {
    deleteChecklist = vi.fn((..._args: unknown[]) => of(null));
    TestBed.configureTestingModule({
      imports: [Host],
      providers: [
        {
          provide: KanbanApiService,
          useValue: { deleteChecklist, createChecklist: vi.fn(() => of(null)) },
        },
        { provide: NotificationService, useValue: { error: vi.fn() } },
      ],
    });
    fixture = TestBed.createComponent(Host);
    el = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('asks for confirmation before deleting a checklist, naming its tasks', () => {
    deleteButton('Compra').click();
    fixture.detectChanges();

    expect(deleteChecklist).not.toHaveBeenCalled();
    const description = document.querySelector('[role="dialog"]')?.textContent ?? '';
    expect(description).toContain('Se eliminará «Compra» con sus 2 tareas');
  });

  it('deletes the checklist only after the user confirms', () => {
    deleteButton('Compra').click();
    fixture.detectChanges();

    dialogButton('Eliminar')!.click();
    fixture.detectChanges();

    expect(deleteChecklist).toHaveBeenCalledWith('k1');
    expect(fixture.componentInstance.changed).toBe(1);
  });

  it('keeps the checklist when the user cancels', () => {
    deleteButton('Compra').click();
    fixture.detectChanges();

    dialogButton('Cancelar')!.click();
    fixture.detectChanges();

    expect(deleteChecklist).not.toHaveBeenCalled();
    expect(el.textContent).toContain('Compra');
  });

  it('hides the delete control when the card is read-only', () => {
    fixture.componentInstance.editable.set(false);
    fixture.detectChanges();

    expect(el.querySelector('button[aria-label="Eliminar la lista Compra"]')).toBeNull();
  });
});
