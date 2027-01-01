import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import {
  FederationApiService,
  LOCATION_ASSIGN,
  NotificationService,
  asApiError,
  injectMessages,
  type AuthProviderInfo,
  type LinkedIdentities,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Section } from '@corelog/ui/section';
import { Button } from 'primeng/button';
import { firstValueFrom } from 'rxjs';

import { CONNECTED_ACCOUNTS_MESSAGES } from './connected-accounts-section.messages';

/** Brand names of the providers; the server sends only their codes in the callback address. */
const PROVIDER_NAMES: Readonly<Partial<Record<string, string>>> = {
  github: 'GitHub',
  google: 'Google',
  microsoft: 'Microsoft',
  gitlab: 'GitLab',
};

function nameOf(id: string): string {
  return PROVIDER_NAMES[id] ?? id;
}

/**
 * Providers the account can sign in with: link one from here (the provider asks for consent and the API
 * brings the browser back to the profile) or unlink one, which the server refuses when it is the only way in.
 */
@Component({
  selector: 'app-profile-connected-accounts-section',
  imports: [Button, ConfirmModal, LoadingSkeleton, Section],
  templateUrl: './connected-accounts-section.html',
  styleUrl: './connected-accounts-section.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfileConnectedAccountsSection {
  private readonly federation = inject(FederationApiService);
  private readonly notifications = inject(NotificationService);
  private readonly assign = inject(LOCATION_ASSIGN);

  protected readonly t = injectMessages(CONNECTED_ACCOUNTS_MESSAGES);

  /** Linked accounts; null while they load. */
  readonly identities = input<LinkedIdentities | null>(null);
  /** True when the linked accounts could not be read. */
  readonly unavailable = input(false);
  /** Providers the server enables. */
  readonly providers = input<readonly AuthProviderInfo[]>([]);
  /** Emitted after a provider was unlinked, so the owner reloads the list. */
  readonly changed = output<void>();

  /** Provider whose request is in flight. */
  protected readonly busy = signal<string | null>(null);
  /** Provider waiting for the confirmation of its unlinking. */
  protected readonly pendingUnlink = signal<string | null>(null);

  protected readonly rows = computed(() => {
    const linked = new Map(
      (this.identities()?.identities ?? []).map((identity) => [identity.provider, identity]),
    );
    return this.providers().map((provider) => ({
      id: provider.id,
      name: nameOf(provider.id),
      linked: linked.get(provider.id) ?? null,
    }));
  });
  protected readonly pendingName = computed(() => nameOf(this.pendingUnlink() ?? ''));

  constructor() {
    // The profile address carries the outcome of a link attempt (see the API contract).
    const query = inject(ActivatedRoute).snapshot.queryParamMap;
    const linked = query.get('linked');
    if (linked) this.notifications.success(this.t().linked(nameOf(linked)));
    if (query.get('error') === 'link_failed') this.notifications.error(this.t().linkFailed);
  }

  /** Starts linking: the provider asks for consent, so the browser leaves the app for it. */
  protected async link(id: string): Promise<void> {
    this.busy.set(id);
    try {
      this.assign(await firstValueFrom(this.federation.link(id)));
    } catch (error) {
      this.busy.set(null);
      const reauth = asApiError(error).code === 'auth.reauth_required';
      this.notifications.error(reauth ? this.t().reauth : this.t().linkFailed);
    }
  }

  protected askUnlink(id: string): void {
    this.pendingUnlink.set(id);
  }

  protected cancelUnlink(): void {
    this.pendingUnlink.set(null);
  }

  protected async confirmUnlink(): Promise<void> {
    const id = this.pendingUnlink();
    if (!id) return;
    this.busy.set(id);
    try {
      await firstValueFrom(this.federation.unlink(id));
      this.notifications.success(this.t().unlinked(nameOf(id)));
      this.changed.emit();
    } catch (error) {
      const lastMethod = asApiError(error).code === 'auth.last_sign_in_method';
      this.notifications.error(lastMethod ? this.t().lastMethod : this.t().unlinkFailed);
    } finally {
      this.pendingUnlink.set(null);
      this.busy.set(null);
    }
  }
}
