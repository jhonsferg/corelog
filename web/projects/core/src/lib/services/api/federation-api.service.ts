import { HttpClient, HttpContext } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import { SKIP_ERROR_NOTIFICATION, publicRequest } from '../../config/http-context';
import type { AuthSession } from '../../models/auth.model';
import type {
  AuthProviders,
  FederatedSignup,
  FederatedSignupPayload,
  LinkedIdentities,
} from '../../models/federation.model';
import { mapAuthSession, type AuthResponseDto } from './auth-api.service';

interface Envelope<T> {
  readonly data: T;
}

interface ProvidersDto {
  readonly password: boolean;
  readonly providers: readonly { readonly id: string; readonly name: string }[];
}

interface SignupDto {
  readonly provider: string;
  readonly email: string;
  readonly first_name: string;
  readonly last_name: string;
}

interface IdentitiesDto {
  readonly password_set: boolean;
  readonly identities: readonly {
    readonly provider: string;
    readonly email: string;
    readonly linked_at: string;
  }[];
}

/**
 * URL that starts a provider sign-in. The browser navigates to it (the API redirects to the provider and
 * back), so it is a plain address rather than an HTTP call. `redirectTo` must already be an in-app path.
 */
export function oauthStartUrl(
  baseUrl: string,
  provider: string,
  redirectTo: string | null,
): string {
  const path = `${baseUrl}/auth/oauth/${encodeURIComponent(provider)}/start`;
  return redirectTo ? `${path}?redirect_to=${encodeURIComponent(redirectTo)}` : path;
}

/** Federated sign-in: the public provider calls and the linked accounts of the signed-in user. */
@Injectable({ providedIn: 'root' })
export class FederationApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(API_URL);
  private readonly quiet = (): HttpContext => new HttpContext().set(SKIP_ERROR_NOTIFICATION, true);

  /** Sign-in methods the server offers. Public. */
  providers(): Observable<AuthProviders> {
    return this.http
      .get<Envelope<ProvidersDto>>(`${this.baseUrl}/meta/auth-providers`, {
        context: publicRequest(),
      })
      .pipe(
        map(({ data }) => ({
          password: data.password,
          providers: data.providers.map((provider) => ({
            id: provider.id,
            name: provider.name,
          })),
        })),
      );
  }

  /** The provider data of the account waiting for its profile (read from the signup cookie). */
  signupProfile(): Observable<FederatedSignup> {
    return this.http
      .get<Envelope<SignupDto>>(`${this.baseUrl}/auth/oauth/signup`, {
        context: publicRequest(),
        withCredentials: true,
      })
      .pipe(
        map(({ data }) => ({
          provider: data.provider,
          email: data.email,
          firstName: data.first_name,
          lastName: data.last_name,
        })),
      );
  }

  /** Creates the account from the waiting signup and signs it in. The phone is sent only when given. */
  completeSignup(payload: FederatedSignupPayload): Observable<AuthSession> {
    const body: Record<string, unknown> = {
      first_name: payload.firstName,
      last_name: payload.lastName,
      locale: payload.locale ?? 'es',
      consents: payload.consents,
    };
    if (payload.phone) body['phone'] = payload.phone;
    return this.http
      .post<Envelope<AuthResponseDto>>(`${this.baseUrl}/auth/oauth/signup`, body, {
        context: publicRequest(),
        withCredentials: true,
      })
      .pipe(map(({ data }) => mapAuthSession(data)));
  }

  /** Second step of a provider sign-in whose account has two-step verification. */
  completeTwoFactor(code: string): Observable<AuthSession> {
    return this.http
      .post<Envelope<AuthResponseDto>>(
        `${this.baseUrl}/auth/oauth/2fa`,
        { code },
        { context: publicRequest(), withCredentials: true },
      )
      .pipe(map(({ data }) => mapAuthSession(data)));
  }

  /** Linked accounts of the signed-in user, and whether the account has a password. */
  identities(): Observable<LinkedIdentities> {
    return this.http
      .get<Envelope<IdentitiesDto>>(`${this.baseUrl}/users/me/identities`)
      .pipe(
        map(({ data }) => ({
          passwordSet: data.password_set,
          identities: data.identities.map((identity) => ({
            provider: identity.provider,
            email: identity.email,
            linkedAt: identity.linked_at,
          })),
        })),
      );
  }

  /** Starts linking a provider to the signed-in account. The answer is the provider address to visit. */
  link(provider: string): Observable<string> {
    return this.http
      .post<Envelope<{ url: string }>>(
        `${this.baseUrl}/users/me/identities/${encodeURIComponent(provider)}/link`,
        null,
        { context: this.quiet() },
      )
      .pipe(map(({ data }) => data.url));
  }

  /** Unlinks a provider. The server refuses (409 auth.last_sign_in_method) when it is the only way in. */
  unlink(provider: string): Observable<void> {
    return this.http.delete<void>(
      `${this.baseUrl}/users/me/identities/${encodeURIComponent(provider)}`,
      { context: this.quiet() },
    );
  }
}
