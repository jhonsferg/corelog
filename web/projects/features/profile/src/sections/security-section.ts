import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormControl, ReactiveFormsModule } from '@angular/forms';
import {
  AccountSecurityApiService,
  AccountSession,
  AuthProviderInfo,
  AuthStore,
  ChangePasswordPayload,
  FederationApiService,
  LinkedIdentities,
  USER_AGENT_MESSAGES,
  asApiError,
  describeUserAgent,
  injectMessages,
  LOCATION_ASSIGN,
  LOGIN_URL,
  NotificationService,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { Dialog } from '@corelog/ui/dialog';
import { FieldControl, FieldRow } from '@corelog/ui/field-row';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PasswordInput } from '@corelog/ui/password-input';
import { Section, SectionActions } from '@corelog/ui/section';
import { ToneTag } from '@corelog/ui/tone-tag';
import { Button } from 'primeng/button';
import { firstValueFrom } from 'rxjs';

import { messageOr } from '../shared/feature-error';
import { ProfileConnectedAccountsSection } from './connected-accounts-section';
import { ProfilePasswordForm } from './password-form';
import { ProfileTwoFactorSection } from './two-factor-section';
import { SECURITY_SECTION_MESSAGES } from './security-section.messages';

const SESSIONS_PAGE_SIZE = 5;
const MOBILE_PATTERN = /Android|iPhone|iPad|Mobile/i;

/** Password, sessions (first five, then all on request) and account deactivation. */
@Component({
  selector: 'app-profile-security-section',
  imports: [
    Button,
    ConfirmModal,
    DatePipe,
    Dialog,
    FieldRow,
    LoadingSkeleton,
    PasswordInput,
    ProfileConnectedAccountsSection,
    ProfilePasswordForm,
    ProfileTwoFactorSection,
    ReactiveFormsModule,
    Section,
    SectionActions,
    ToneTag,
  ],
  templateUrl: './security-section.html',
  styleUrl: './security-section.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfileSecuritySection {
  private readonly auth = inject(AuthStore);
  private readonly accountSecurity = inject(AccountSecurityApiService);
  private readonly notifications = inject(NotificationService);
  private readonly assignLocation = inject(LOCATION_ASSIGN);
  private readonly loginUrl = inject(LOGIN_URL);
  private readonly federation = inject(FederationApiService);

  protected readonly t = injectMessages(SECURITY_SECTION_MESSAGES);

  /** Linked accounts and whether the account has a password; null while they load. */
  protected readonly identities = signal<LinkedIdentities | null>(null);
  protected readonly linksFailed = signal(false);
  protected readonly providers = signal<readonly AuthProviderInfo[]>([]);
  /** Password sign-in is on for the server: only then a password can be created from the reset page. */
  protected readonly passwordMode = signal(true);
  /** Accounts created through a provider may have no password: the password form is replaced. */
  protected readonly passwordSet = computed(() => this.identities()?.passwordSet ?? true);
  private readonly agentTexts = injectMessages(USER_AGENT_MESSAGES);
  protected readonly describeAgent = (userAgent: string) =>
    describeUserAgent(userAgent, this.agentTexts());

  protected isMobile(userAgent: string): boolean {
    return MOBILE_PATTERN.test(userAgent);
  }

  protected readonly savingPassword = signal(false);
  protected readonly sessions = signal<AccountSession[] | null>(null);
  protected readonly sessionsError = signal<string | null>(null);
  protected readonly savingSessions = signal(false);
  protected readonly confirmOthersOpen = signal(false);
  protected readonly showAll = signal(false);
  protected readonly visibleSessions = computed(() => {
    const all = this.sessions() ?? [];
    return this.showAll() ? all : all.slice(0, SESSIONS_PAGE_SIZE);
  });
  protected readonly hiddenCount = computed(
    () => (this.sessions()?.length ?? 0) - this.visibleSessions().length,
  );
  protected readonly moreLabel = computed(() => this.t().showMore(this.hiddenCount()));
  protected readonly hasOtherSessions = computed(() =>
    (this.sessions() ?? []).some((session) => !session.current),
  );

  protected readonly deactivateOpen = signal(false);
  protected readonly deactivating = signal(false);
  protected readonly deactivatePassword = new FormControl('', { nonNullable: true });
  private readonly typedPassword = toSignal(this.deactivatePassword.valueChanges, {
    initialValue: '',
  });
  /** Without a password the confirmation is the recent session the server checks, so no password is typed. */
  protected readonly canDeactivate = computed(
    () => (!this.passwordSet() || this.typedPassword().length > 0) && !this.deactivating(),
  );

  constructor() {
    void this.loadSessions();
    void this.loadLinks();
    void this.loadProviders();
  }

  /** Reloads the linked accounts and the password flag. Also runs after a provider was unlinked. */
  protected async loadLinks(): Promise<void> {
    try {
      this.identities.set(await firstValueFrom(this.federation.identities()));
      this.linksFailed.set(false);
    } catch {
      this.linksFailed.set(true);
    }
  }

  private async loadProviders(): Promise<void> {
    try {
      const methods = await firstValueFrom(this.federation.providers());
      this.passwordMode.set(methods.password);
      this.providers.set(methods.providers);
    } catch {
      // Without the list the connected accounts stay empty; the password form is kept.
    }
  }

  /** Saves the password; failures are reported here and rethrown so the form keeps its values. */
  protected readonly changePassword = async (payload: ChangePasswordPayload): Promise<void> => {
    this.savingPassword.set(true);
    try {
      await this.auth.changePassword(payload);
      this.notifications.success(this.t().passwordChanged);
    } catch (error) {
      this.notifications.error(messageOr(error, this.t().passwordFailed));
      throw error;
    } finally {
      this.savingPassword.set(false);
    }
  };

  protected async revokeSession(id: string): Promise<void> {
    this.savingSessions.set(true);
    try {
      await firstValueFrom(this.accountSecurity.revokeSession(id));
      this.notifications.success(this.t().sessionClosed);
      await this.loadSessions();
    } catch (error) {
      this.notifications.error(messageOr(error, this.t().sessionFailed));
    } finally {
      this.savingSessions.set(false);
    }
  }

  protected async revokeOtherSessions(): Promise<void> {
    this.confirmOthersOpen.set(false);
    this.savingSessions.set(true);
    try {
      await firstValueFrom(this.accountSecurity.revokeOtherSessions());
      this.notifications.success(this.t().othersClosed);
      await this.loadSessions();
    } catch (error) {
      this.notifications.error(messageOr(error, this.t().othersFailed));
    } finally {
      this.savingSessions.set(false);
    }
  }

  protected openDeactivate(): void {
    this.deactivateOpen.set(true);
  }

  protected closeDeactivate(): void {
    this.deactivateOpen.set(false);
    this.deactivatePassword.reset('');
  }

  protected async deactivate(): Promise<void> {
    this.deactivating.set(true);
    try {
      const password = this.passwordSet() ? this.deactivatePassword.value : '';
      await firstValueFrom(this.accountSecurity.deactivateAccount(password));
      this.auth.logout();
      this.notifications.success(this.t().deactivated);
      // The login page belongs to another application: a full-page move, not a router navigation.
      this.assignLocation(this.loginUrl);
    } catch (error) {
      const reauth = asApiError(error).code === 'auth.reauth_required';
      this.notifications.error(
        reauth ? this.t().reauthRequired : messageOr(error, this.t().deactivateFailed),
      );
    } finally {
      this.deactivating.set(false);
    }
  }

  private async loadSessions(): Promise<void> {
    try {
      this.sessions.set(await firstValueFrom(this.accountSecurity.listSessions()));
      this.sessionsError.set(null);
    } catch (error) {
      this.sessionsError.set(messageOr(error, this.t().sessionsFailed));
    }
  }
}
