import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, input, output, signal } from '@angular/core';
import {
  AuthStore,
  KanbanApiService,
  NotificationService,
  injectMessages,
  type KanbanComment,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { Button } from 'primeng/button';
import { Textarea } from 'primeng/textarea';
import { Observable } from 'rxjs';

import { CARD_COMMENTS_MESSAGES } from './card-comments.messages';

/**
 * Comments of a card. Commenters and above write comments and edit and delete their own; board owners delete any.
 * Deleting asks for confirmation first.
 */
@Component({
  selector: 'app-card-comments',
  imports: [Button, ConfirmModal, DatePipe, Textarea],
  templateUrl: './card-comments.html',
  styleUrl: './card-comments.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardComments {
  readonly cardId = input.required<string>();
  readonly comments = input<readonly KanbanComment[]>([]);
  /** Whether the signed-in user may write comments (commenters, editors and owners). */
  readonly commentable = input(false);
  readonly owner = input(false);
  readonly changed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);
  private readonly auth = inject(AuthStore);

  protected readonly t = injectMessages(CARD_COMMENTS_MESSAGES);
  protected readonly editing = signal<string | null>(null);
  /** Comment waiting for confirmation before it is deleted. */
  protected readonly pendingRemove = signal<string | null>(null);

  protected mine(comment: KanbanComment): boolean {
    return comment.authorId !== null && comment.authorId === this.auth.user()?.id;
  }

  protected add(box: HTMLTextAreaElement): void {
    const body = box.value.trim();
    if (!body) return;
    box.value = '';
    this.apply(this.api.createComment(this.cardId(), body));
  }

  protected save(id: string, box: HTMLTextAreaElement): void {
    const body = box.value.trim();
    if (!body) return;
    this.editing.set(null);
    this.apply(this.api.updateComment(id, body));
  }

  protected askRemove(id: string): void {
    this.pendingRemove.set(id);
  }

  protected confirmRemove(): void {
    const id = this.pendingRemove();
    if (!id) return;
    this.pendingRemove.set(null);
    this.apply(this.api.deleteComment(id));
  }

  private apply(change: Observable<unknown>): void {
    change.subscribe({
      next: () => this.changed.emit(),
      error: (error: unknown) => {
        this.notify.error(error);
        this.changed.emit();
      },
    });
  }
}
