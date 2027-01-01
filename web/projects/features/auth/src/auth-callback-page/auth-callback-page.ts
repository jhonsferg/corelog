import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import {
  AuthStore,
  HOME_URL,
  LOCATION_ASSIGN,
  injectMessages,
  safeRedirect,
} from '@corelog/core';

import { goAfterAuth } from '../auth-navigation';
import { AuthLayout } from '../shared/auth-layout';
import { AUTH_CALLBACK_MESSAGES } from './auth-callback-page.messages';

/**
 * Landing page of a provider sign-in. The API has set the refresh cookie; this page renews the session with it,
 * then moves to the in-app path the sign-in started from (validated, the home page otherwise).
 */
@Component({
  selector: 'app-auth-callback-page',
  imports: [AuthLayout, RouterLink],
  templateUrl: './auth-callback-page.html',
  styleUrl: './auth-callback-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AuthCallbackPage {
  private readonly auth = inject(AuthStore);
  private readonly router = inject(Router);
  private readonly home = inject(HOME_URL);
  private readonly assign = inject(LOCATION_ASSIGN);

  protected readonly t = injectMessages(AUTH_CALLBACK_MESSAGES);
  private readonly target = safeRedirect(
    inject(ActivatedRoute).snapshot.queryParamMap.get('redirect_to'),
    this.home,
  );
  protected readonly failed = signal(false);

  constructor() {
    void this.finish();
  }

  private async finish(): Promise<void> {
    try {
      await this.auth.resumeFromRefreshCookie();
    } catch {
      this.failed.set(true);
      return;
    }
    goAfterAuth(this.target, this.router, this.assign);
  }
}
