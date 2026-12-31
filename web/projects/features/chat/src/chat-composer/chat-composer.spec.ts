import { signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { vi } from 'vitest';

import { ChatStore } from '../chat-store';
import { ChatComposer } from './chat-composer';

async function setup(stored: boolean): Promise<{
  fixture: ComponentFixture<ChatComposer>;
  send: ReturnType<typeof vi.fn>;
}> {
  const send = vi.fn(() => Promise.resolve(stored));
  const store = {
    selectedId: signal<string | null>('c1'),
    sending: signal(false),
    send,
  };
  TestBed.configureTestingModule({
    imports: [ChatComposer],
    providers: [{ provide: ChatStore, useValue: store }],
  });
  const fixture = TestBed.createComponent(ChatComposer);
  // ngModel writes its first value later: typing before that would be overwritten.
  await settle(fixture);
  return { fixture, send };
}

function box(fixture: ComponentFixture<ChatComposer>): HTMLTextAreaElement {
  const textarea = (fixture.nativeElement as HTMLElement).querySelector('textarea');
  if (!textarea) throw new Error('message box missing');
  return textarea;
}

function type(fixture: ComponentFixture<ChatComposer>, text: string): HTMLTextAreaElement {
  const textarea = box(fixture);
  textarea.value = text;
  textarea.dispatchEvent(new Event('input'));
  fixture.detectChanges();
  return textarea;
}

function press(textarea: HTMLTextAreaElement, init: KeyboardEventInit): void {
  const event = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init });
  textarea.dispatchEvent(event);
}

/** Lets the pending writes and the after-render hooks run. */
async function settle(fixture: ComponentFixture<ChatComposer>): Promise<void> {
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
  await fixture.whenStable();
}

describe('ChatComposer', () => {
  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('sends on Enter, clears the box and keeps the focus in it', async () => {
    const { fixture, send } = await setup(true);
    const textarea = type(fixture, 'hola equipo');
    press(textarea, { key: 'Enter' });
    await settle(fixture);
    expect(send).toHaveBeenCalledWith('hola equipo');
    expect(box(fixture).value).toBe('');
    expect(document.activeElement).toBe(box(fixture));
  });

  it('starts a new line on Shift+Enter instead of sending', async () => {
    const { fixture, send } = await setup(true);
    const textarea = type(fixture, 'primera línea');
    press(textarea, { key: 'Enter', shiftKey: true });
    await settle(fixture);
    expect(send).not.toHaveBeenCalled();
    expect(box(fixture).value).toBe('primera línea');
  });

  it('does not send an empty or blank box', async () => {
    const { fixture, send } = await setup(true);
    const textarea = type(fixture, '   ');
    press(textarea, { key: 'Enter' });
    await settle(fixture);
    expect(send).not.toHaveBeenCalled();
  });

  it('keeps the text when the message was not stored', async () => {
    const { fixture, send } = await setup(false);
    const textarea = type(fixture, 'no se guardó');
    press(textarea, { key: 'Enter' });
    await settle(fixture);
    expect(send).toHaveBeenCalledWith('no se guardó');
    expect(box(fixture).value).toBe('no se guardó');
  });

  it('bounds the box to the message length limit', async () => {
    const { fixture } = await setup(true);
    expect(box(fixture).getAttribute('maxlength')).toBe('4000');
  });
});
