import { TestBed } from '@angular/core/testing';
import type { MeetingLobbyRequest } from '@corelog/core';

import { MeetingHostPanel } from './meeting-host-panel';

const WAITING: readonly MeetingLobbyRequest[] = [
  { id: 'q1', displayName: 'Visita', createdAt: '2026-01-05T15:02:00Z' },
  { id: 'q2', displayName: 'Luis', createdAt: '2026-01-05T15:03:00Z' },
];

function setup(waiting: readonly MeetingLobbyRequest[]) {
  TestBed.configureTestingModule({ imports: [MeetingHostPanel] });
  const fixture = TestBed.createComponent(MeetingHostPanel);
  fixture.componentRef.setInput('waiting', waiting);
  fixture.detectChanges();
  return fixture;
}

function buttonWithText(root: HTMLElement, text: string): HTMLButtonElement {
  const found = Array.from(root.querySelectorAll('button')).find((button) =>
    button.textContent?.includes(text),
  );
  if (!found) throw new Error(`no button "${text}"`);
  return found;
}

describe('MeetingHostPanel lobby requests', () => {
  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('lists the people waiting in the lobby with their names', () => {
    const fixture = setup(WAITING);
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';

    expect(text).toContain('En la sala de espera (2)');
    expect(text).toContain('Visita');
    expect(text).toContain('Luis');
  });

  it('says so when nobody waits', () => {
    const fixture = setup([]);
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';

    expect(text).toContain('En la sala de espera (0)');
    expect(text).toContain('Nadie espera para entrar.');
  });

  it('emits the request of the admit and deny buttons', () => {
    const fixture = setup(WAITING);
    const root = fixture.nativeElement as HTMLElement;
    const admitted: MeetingLobbyRequest[] = [];
    const denied: MeetingLobbyRequest[] = [];
    fixture.componentInstance.admit.subscribe((request) => admitted.push(request));
    fixture.componentInstance.deny.subscribe((request) => denied.push(request));

    buttonWithText(root, 'Admitir').click();
    buttonWithText(root, 'Rechazar').click();

    expect(admitted).toEqual([WAITING[0]]);
    expect(denied).toEqual([WAITING[0]]);
  });
});
