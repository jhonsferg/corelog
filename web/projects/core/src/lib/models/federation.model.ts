import type { PhoneValue } from './country.model';
import type { ConsentRef } from './legal.model';

/** A sign-in provider the server has enabled (GET /meta/auth-providers). */
export interface AuthProviderInfo {
  readonly id: string;
  readonly name: string;
}

/** Sign-in methods the server offers. `password` is false when password sign-in is switched off. */
export interface AuthProviders {
  readonly password: boolean;
  readonly providers: readonly AuthProviderInfo[];
}

/** External account linked to the signed-in user. */
export interface LinkedIdentity {
  readonly provider: string;
  readonly email: string;
  readonly linkedAt: string;
}

export interface LinkedIdentities {
  /** False when the account has no local password (it was created through a provider). */
  readonly passwordSet: boolean;
  readonly identities: readonly LinkedIdentity[];
}

/** What the provider told us about a new account, before its profile is completed. */
export interface FederatedSignup {
  readonly provider: string;
  readonly email: string;
  readonly firstName: string;
  readonly lastName: string;
}

/** Profile completed for an account created through a provider. The phone is optional. */
export interface FederatedSignupPayload {
  readonly firstName: string;
  readonly lastName: string;
  readonly phone?: PhoneValue;
  readonly locale?: string;
  readonly consents: readonly ConsentRef[];
}
