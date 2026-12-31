import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, input, output, signal } from '@angular/core';
import {
  AuthStore,
  KanbanApiService,
  NotificationService,
  type KanbanComment,
} from '@corelog/core';
import { Button } from 'primeng/button';
import { Textarea } from 'primeng/textarea';
import { Observable } from 'rxjs';

/** Comments of a card. Authors edit and delete their own; board owners delete any. */
@Component({
  selector: 'app-card-comments',
  imports: [Button, DatePipe, Textarea],
  templateUrl: './card-comments.html',
  styleUrl: './card-comments.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardComments {
  readonly cardId = input.required<string>();
  readonly comments = input<readonly KanbanComment[]>([]);
  readonly editable = input(false);
  readonly owner = input(false);
  readonly changed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);
  private readonly auth = inject(AuthStore);

  protected readonly editing = signal<string | null>(null);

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

  protected remove(id: string): void {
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
