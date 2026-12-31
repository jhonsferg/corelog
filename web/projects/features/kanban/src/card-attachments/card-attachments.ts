import { ChangeDetectionStrategy, Component, inject, input, output } from '@angular/core';
import {
  KanbanApiService,
  LanguageService,
  NotificationService,
  injectMessages,
  type KanbanAttachment,
} from '@corelog/core';
import { Button } from 'primeng/button';
import { Observable } from 'rxjs';

import { CARD_ATTACHMENTS_MESSAGES } from './card-attachments.messages';

/** Largest file accepted by the client; the server enforces its own limit too. */
const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024;

/** Files attached to a card: download, upload and delete. */
@Component({
  selector: 'app-card-attachments',
  imports: [Button],
  templateUrl: './card-attachments.html',
  styleUrl: './card-attachments.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardAttachments {
  readonly cardId = input.required<string>();
  readonly attachments = input<readonly KanbanAttachment[]>([]);
  readonly editable = input(false);
  readonly changed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);
  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(CARD_ATTACHMENTS_MESSAGES);

  protected upload(event: Event): void {
    const field = event.target as HTMLInputElement;
    const file = field.files?.item(0) ?? null;
    field.value = '';
    if (!file) return;
    if (file.size > MAX_ATTACHMENT_BYTES) {
      this.notify.error(this.t().tooLarge);
      return;
    }
    this.apply(this.api.uploadAttachment(this.cardId(), file));
  }

  protected remove(id: string): void {
    this.apply(this.api.deleteAttachment(id));
  }

  protected download(attachment: KanbanAttachment): void {
    this.api.downloadAttachment(attachment).subscribe({
      error: (error: unknown) => this.notify.error(error),
    });
  }

  protected formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${this.round(bytes / 1024)} KB`;
    return `${this.round(bytes / (1024 * 1024))} MB`;
  }

  private round(value: number): string {
    return value.toLocaleString(this.language(), { maximumFractionDigits: 1 });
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
