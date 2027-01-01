import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { injectMessages } from '@corelog/core';
import { Button } from 'primeng/button';
import { Textarea } from 'primeng/textarea';

import { ChatStore } from '../chat-store';
import { CHAT_COMPOSER_MESSAGES } from './chat-composer.messages';

/** Longest body of a message (the API limit, in characters). */
export const MESSAGE_MAX_LENGTH = 4000;

/**
 * Writes and sends a message to the open conversation. On a computer Enter sends and Shift+Enter
 * breaks the line; on touch screens Enter breaks the line and the send button sends. The box grows
 * with its text and keeps the focus after a message is sent.
 */
@Component({
  selector: 'app-chat-composer',
  imports: [Button, FormsModule, Textarea],
  templateUrl: './chat-composer.html',
  styleUrl: './chat-composer.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatComposer {
  protected readonly store = inject(ChatStore);
  protected readonly t = injectMessages(CHAT_COMPOSER_MESSAGES);
  protected readonly maxLength = MESSAGE_MAX_LENGTH;
  protected readonly draft = signal('');
  protected readonly canSend = computed(() => this.draft().trim() !== '' && !this.store.sending());
  private readonly input = viewChild<ElementRef<HTMLTextAreaElement>>('input');
  private readonly injector = inject(Injector);
  private readonly touch =
    typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches;

  constructor() {
    // A draft belongs to one conversation: switching conversations clears it.
    effect(() => {
      this.store.selectedId();
      untracked(() => this.draft.set(''));
    });
  }

  /** Grows the box to fit the text as the user types. */
  protected onInput(): void {
    this.resize();
  }

  protected onKeydown(event: KeyboardEvent): void {
    if (event.key !== 'Enter' || event.shiftKey || event.isComposing || this.touch) return;
    event.preventDefault();
    void this.send();
  }

  protected async send(): Promise<void> {
    if (!this.canSend()) return;
    const text = this.draft();
    const sent = await this.store.send(text);
    // Text typed while the message was on its way stays in the box.
    if (sent && this.draft() === text) {
      this.draft.set('');
    }
    if (sent) {
      this.keepFocus();
    }
  }

  /** Puts the caret back in the box once the cleared draft is drawn, ready for the next message. */
  private keepFocus(): void {
    afterNextRender(
      () => {
        this.resize();
        this.input()?.nativeElement.focus();
      },
      { injector: this.injector },
    );
  }

  /** Sets the box height to its content; the CSS maximum keeps long messages scrollable. */
  private resize(): void {
    const element = this.input()?.nativeElement;
    if (!element) return;
    element.style.height = 'auto';
    element.style.height = `${element.scrollHeight}px`;
  }
}
