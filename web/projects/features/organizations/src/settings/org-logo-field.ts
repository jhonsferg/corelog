import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  booleanAttribute,
  inject,
  input,
  signal,
  viewChild,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Button } from 'primeng/button';
import {
  LOGO_MIME_TYPES,
  NotificationService,
  OrganizationAdminStore,
  injectMessages,
  validateLogoFile,
  LOGO_ERROR_MESSAGES,
} from '@corelog/core';
import { firstValueFrom } from 'rxjs';

import { ADMIN_ERROR_MESSAGES } from '../shared/admin-error.messages';
import { adminErrorMessage } from '../shared/admin-error-message';
import { ORG_LOGO_FIELD_MESSAGES } from './org-logo-field.messages';

/** Organization logo: preview, upload with client validation (PNG, JPEG, WebP, at most 2 MB) and removal. */
@Component({
  selector: 'app-org-logo-field',
  imports: [Button],
  templateUrl: './org-logo-field.html',
  styleUrl: './org-logo-field.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OrgLogoField {
  private readonly admin = inject(OrganizationAdminStore);
  private readonly notify = inject(NotificationService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly fileInput = viewChild.required<ElementRef<HTMLInputElement>>('fileInput');

  readonly organizationId = input.required<string>();
  readonly organizationName = input.required<string>();
  readonly canEdit = input(false, { transform: booleanAttribute });

  protected readonly t = injectMessages(ORG_LOGO_FIELD_MESSAGES);
  private readonly adminTexts = injectMessages(ADMIN_ERROR_MESSAGES);
  private readonly logoTexts = injectMessages(LOGO_ERROR_MESSAGES);

  protected readonly logoUrl = this.admin.logoUrl;
  protected readonly busy = signal(false);
  protected readonly clientError = signal<string | null>(null);
  protected readonly accept = LOGO_MIME_TYPES.join(',');

  protected chooseFile(): void {
    this.fileInput().nativeElement.click();
  }

  protected onFileChosen(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    const problem = validateLogoFile(file, this.logoTexts());
    this.clientError.set(problem);
    if (problem) return;

    this.busy.set(true);
    this.admin
      .uploadLogo(this.organizationId(), file)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.busy.set(false);
          this.notify.success(this.t().updated);
        },
        error: (error: unknown) => {
          this.busy.set(false);
          this.notify.error(adminErrorMessage(error, this.t().uploadFallback, this.adminTexts()));
        },
      });
  }

  protected removeLogo(): void {
    this.busy.set(true);
    firstValueFrom(this.admin.removeLogo(this.organizationId()))
      .then(() => {
        this.notify.success(this.t().removed);
      })
      .catch((error: unknown) => {
        this.notify.error(adminErrorMessage(error, this.t().removeFallback, this.adminTexts()));
      })
      .finally(() => {
        this.busy.set(false);
      });
  }
}
