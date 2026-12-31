import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import {
  NotificationApiService,
  injectMessages,
  type EmailNotificationMode,
  type NotificationPreferencesChange,
} from '@corelog/core';
import { Section } from '@corelog/ui/section';
import { SelectField, type SelectFieldOption } from '@corelog/ui/select-field';
import { ToggleSwitch } from 'primeng/toggleswitch';

import { messageOr } from '../shared/feature-error';
import { NOTIFICATIONS_SECTION_MESSAGES } from './notifications-section.messages';

const EMAIL_MODE_VALUES: readonly EmailNotificationMode[] = ['immediate', 'daily', 'off'];

/** In-app and email notification preferences. */
@Component({
  selector: 'app-profile-notifications-section',
  imports: [FormsModule, Section, SelectField, ToggleSwitch],
  templateUrl: './notifications-section.html',
  styleUrl: './notifications-section.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfileNotificationsSection {
  private readonly preferences = inject(NotificationApiService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly t = injectMessages(NOTIFICATIONS_SECTION_MESSAGES);
  /** Null while the preference is not loaded (or not available): the switch stays disabled. */
  protected readonly inAppEnabled = signal<boolean | null>(null);
  /** True until the preferences answer; the switch shows a spinner and stays disabled meanwhile. */
  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);
  protected readonly status = signal<string | null>(null);
  protected readonly emailModes = computed<readonly SelectFieldOption[]>(() =>
    EMAIL_MODE_VALUES.map((value) => ({ value, label: this.t().modes[value] })),
  );
  protected readonly emailMode = signal<EmailNotificationMode>('immediate');
  protected readonly notifyOwnActions = signal(false);

  constructor() {
    this.preferences
      .getPreferences()
      .pipe(takeUntilDestroyed())
      .subscribe({
        next: (prefs) => {
          this.inAppEnabled.set(prefs.inApp);
          this.emailMode.set(prefs.email ?? 'immediate');
          this.notifyOwnActions.set(prefs.notifyOwnActions ?? false);
          this.loading.set(false);
        },
        error: () => this.loading.set(false),
      });
  }

  protected toggleInApp(checked: boolean): void {
    const previous = this.inAppEnabled();
    this.inAppEnabled.set(checked);
    this.error.set(null);
    this.preferences
      .updatePreferences(checked)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (saved) => {
          this.inAppEnabled.set(saved.inApp);
          this.status.set(saved.inApp ? this.t().inAppOn : this.t().inAppOff);
        },
        error: (failure: unknown) => {
          this.inAppEnabled.set(previous);
          this.error.set(messageOr(failure, this.t().saveFailed));
        },
      });
  }

  protected changeEmailMode(mode: string | null): void {
    if (mode !== 'immediate' && mode !== 'daily' && mode !== 'off') return;
    const previous = this.emailMode();
    this.emailMode.set(mode);
    this.save({ email: mode }, this.t().emailSaved, () => this.emailMode.set(previous));
  }

  protected toggleOwnActions(checked: boolean): void {
    const previous = this.notifyOwnActions();
    this.notifyOwnActions.set(checked);
    this.save(
      { notifyOwnActions: checked },
      checked ? this.t().ownOn : this.t().ownOff,
      () => this.notifyOwnActions.set(previous),
    );
  }

  /** The in-app flag is required by the API, so every change sends the current value with it. */
  private save(change: NotificationPreferencesChange, message: string, restore: () => void): void {
    this.error.set(null);
    this.preferences
      .updatePreferences(this.inAppEnabled() ?? true, change)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => this.status.set(message),
        error: (failure: unknown) => {
          restore();
          this.error.set(messageOr(failure, this.t().saveFailed));
        },
      });
  }
}
