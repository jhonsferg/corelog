import { ChangeDetectionStrategy, Component, inject, input, output } from '@angular/core';
import { KanbanApiService, NotificationService, type KanbanAttachment } from '@corelog/core';
import { Button } from 'primeng/button';
import { Observable } from 'rxjs';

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

  protected upload(event: Event): void {
    const field = event.target as HTMLInputElement;
    const file = field.files?.item(0) ?? null;
    field.value = '';
    if (!file) return;
    if (file.size > MAX_ATTACHMENT_BYTES) {
      this.notify.error('El archivo supera el límite de 10 MB.');
      return;
    }
    this.apply(this.api.uploadAttachment(this.cardId(), file));
  }

  protected remove(id: string): void {
    this.apply(this.api.deleteAttachment(id));
  }

  protected download(attachment: KanbanAttachment): void {
    this.api.downloadAttachment(attachment).subscribe({
      next: (blob: Blob) => this.save(blob, attachment.fileName),
      error: (error: unknown) => this.notify.error(error),
    });
  }

  protected formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${this.round(bytes / 1024)} KB`;
    return `${this.round(bytes / (1024 * 1024))} MB`;
  }

  private round(value: number): string {
    return value.toLocaleString('es-ES', { maximumFractionDigits: 1 });
  }

  private save(blob: Blob, fileName: string): void {
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = fileName;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url));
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
