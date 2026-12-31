import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Button } from 'primeng/button';
import { Textarea } from 'primeng/textarea';

import { ChatStore } from '../chat-store';

/** Longest body of a message (the API limit, in characters). */
export const MESSAGE_MAX_LENGTH = 4000;

/**
 * Writes and sends a message to the open conversation. On a computer Enter sends and Shift+Enter
 * breaks the line; on touch screens Enter breaks the line and the send button sends.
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
  protected readonly maxLength = MESSAGE_MAX_LENGTH;
  protected readonly draft = signal('');
  protected readonly canSend = computed(
    () => this.draft().trim() !== '' && !this.store.sending(),
  );
  private readonly touch =
    typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches;

  constructor() {
    // A draft belongs to one conversation: switching conversations clears it.
    effect(() => {
      this.store.selectedId();
      untracked(() => this.draft.set(''));
    });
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
  }
}
