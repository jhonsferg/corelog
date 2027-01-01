import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { provideCorelogTesting } from '../../../testing';
import { authInterceptor } from '../../interceptors/auth.interceptor';
import { errorInterceptor } from '../../interceptors/error.interceptor';
import { FederationApiService, oauthStartUrl } from './federation-api.service';

const USER_RESPONSE = {
  id: 'u-1',
  name: 'Ada',
  email: 'ada@example.com',
  role: 'user',
  created_at: '2026-01-01T00:00:00Z',
};

function setup(): { service: FederationApiService; http: HttpTestingController } {
  TestBed.configureTestingModule({
    providers: [
      provideCorelogTesting(),
      provideHttpClient(withInterceptors([authInterceptor, errorInterceptor])),
      provideHttpClientTesting(),
    ],
  });
  return {
    service: TestBed.inject(FederationApiService),
    http: TestBed.inject(HttpTestingController),
  };
}

describe('oauthStartUrl', () => {
  it('points at the start endpoint of the provider and encodes the return path', () => {
    expect(oauthStartUrl('/api/v1', 'github', '/workspace/issues?x=1')).toBe(
      '/api/v1/auth/oauth/github/start?redirect_to=%2Fworkspace%2Fissues%3Fx%3D1',
    );
  });

  it('omits redirect_to when there is no return path', () => {
    expect(oauthStartUrl('/api/v1', 'gitlab', null)).toBe('/api/v1/auth/oauth/gitlab/start');
  });
});

describe('FederationApiService', () => {
  beforeEach(() => localStorage.clear());

  it('lists the enabled providers without sending a token', () => {
    const { service, http } = setup();
    let result: unknown;

    service.providers().subscribe((value) => (result = value));

    const request = http.expectOne('/api/v1/meta/auth-providers');
    expect(request.request.method).toBe('GET');
    expect(request.request.headers.has('Authorization')).toBe(false);
    request.flush({
      data: {
        password: false,
        providers: [{ id: 'github', name: 'GitHub' }],
      },
    });

    expect(result).toEqual({ password: false, providers: [{ id: 'github', name: 'GitHub' }] });
  });

  it('reads the provider data of the waiting signup with the signup cookie', () => {
    const { service, http } = setup();
    let result: unknown;

    service.signupProfile().subscribe((value) => (result = value));

    const request = http.expectOne('/api/v1/auth/oauth/signup');
    expect(request.request.withCredentials).toBe(true);
    request.flush({
      data: {
        provider: 'google',
        email: 'ada@example.com',
        first_name: 'Ada',
        last_name: 'Lovelace',
      },
    });

    expect(result).toEqual({
      provider: 'google',
      email: 'ada@example.com',
      firstName: 'Ada',
      lastName: 'Lovelace',
    });
  });

  it('completes the signup with snake_case fields and omits a missing phone', () => {
    const { service, http } = setup();
    let session: unknown;

    service
      .completeSignup({
        firstName: 'Ada',
        lastName: 'Lovelace',
        consents: [{ slug: 'privacy_policy', version: 1 }],
      })
      .subscribe((value) => (session = value));

    const request = http.expectOne('/api/v1/auth/oauth/signup');
    expect(request.request.withCredentials).toBe(true);
    expect(request.request.body).toEqual({
      first_name: 'Ada',
      last_name: 'Lovelace',
      locale: 'es',
      consents: [{ slug: 'privacy_policy', version: 1 }],
    });
    request.flush({ data: { token: 'tok', user: USER_RESPONSE } });

    expect(session).toMatchObject({ token: 'tok', user: { email: 'ada@example.com' } });
  });

  it('sends the phone of the signup when one is given', () => {
    const { service, http } = setup();

    service
      .completeSignup({
        firstName: 'Ada',
        lastName: 'Lovelace',
        phone: { country: 'PE', number: '912345678' },
        consents: [],
      })
      .subscribe();

    const request = http.expectOne('/api/v1/auth/oauth/signup');
    expect(request.request.body).toMatchObject({
      phone: { country: 'PE', number: '912345678' },
    });
    request.flush({ data: { token: 'tok', user: USER_RESPONSE } });
  });

  it('sends the second-step code with the challenge cookie', () => {
    const { service, http } = setup();
    let session: unknown;

    service.completeTwoFactor('123456').subscribe((value) => (session = value));

    const request = http.expectOne('/api/v1/auth/oauth/2fa');
    expect(request.request.body).toEqual({ code: '123456' });
    expect(request.request.withCredentials).toBe(true);
    request.flush({ data: { token: 'tok', user: USER_RESPONSE } });

    expect(session).toMatchObject({ token: 'tok' });
  });

  it('maps the linked accounts and the password flag', () => {
    const { service, http } = setup();
    let result: unknown;

    service.identities().subscribe((value) => (result = value));

    http.expectOne('/api/v1/users/me/identities').flush({
      data: {
        password_set: false,
        identities: [{ provider: 'github', email: 'ada@example.com', linked_at: '2026-01-02' }],
      },
    });

    expect(result).toEqual({
      passwordSet: false,
      identities: [{ provider: 'github', email: 'ada@example.com', linkedAt: '2026-01-02' }],
    });
  });

  it('returns the provider address to visit when linking', () => {
    const { service, http } = setup();
    let url: string | undefined;

    service.link('gitlab').subscribe((value) => (url = value));

    const request = http.expectOne('/api/v1/users/me/identities/gitlab/link');
    expect(request.request.method).toBe('POST');
    request.flush({ data: { url: 'https://gitlab.example/oauth' } });

    expect(url).toBe('https://gitlab.example/oauth');
  });

  it('removes a linked account with a DELETE request', () => {
    const { service, http } = setup();
    let done = false;

    service.unlink('google').subscribe(() => (done = true));

    const request = http.expectOne('/api/v1/users/me/identities/google');
    expect(request.request.method).toBe('DELETE');
    request.flush(null, { status: 204, statusText: 'No Content' });

    expect(done).toBe(true);
  });
});
