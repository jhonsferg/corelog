import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import {
  API_URL,
  type AuthProviderInfo,
  LOCATION_ASSIGN,
  injectMessages,
  oauthStartUrl,
} from '@corelog/core';
import { Button } from 'primeng/button';

import { FEDERATED_BUTTONS_MESSAGES } from './federated-buttons.messages';

/** Short mark shown inside each button. The brand logos are not bundled, so the name gives the letters. */
const MARKS: Readonly<Partial<Record<string, string>>> = {
  github: 'GH',
  google: 'G',
  microsoft: 'MS',
  gitlab: 'GL',
};

/**
 * Compact row of provider buttons. Each one starts the provider sign-in with a full-page move to the
 * API, which redirects back into the web app once the provider has answered.
 */
@Component({
  selector: 'app-federated-buttons',
  imports: [Button],
  templateUrl: './federated-buttons.html',
  styleUrl: './federated-buttons.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class FederatedButtons {
  readonly providers = input.required<readonly AuthProviderInfo[]>();
  /** In-app path to return to after the sign-in; null when there is none. */
  readonly returnUrl = input<string | null>(null);

  protected readonly t = injectMessages(FEDERATED_BUTTONS_MESSAGES);
  private readonly apiBase = inject(API_URL);
  private readonly assign = inject(LOCATION_ASSIGN);

  protected readonly items = computed(() =>
    this.providers().map((provider) => ({
      id: provider.id,
      label: this.t().continueWith(provider.name),
      mark: MARKS[provider.id] ?? provider.name.charAt(0).toUpperCase(),
      href: oauthStartUrl(this.apiBase, provider.id, this.returnUrl()),
    })),
  );

  protected go(href: string): void {
    this.assign(href);
  }
}
