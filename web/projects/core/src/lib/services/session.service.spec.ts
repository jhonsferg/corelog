import { TestBed } from '@angular/core/testing';

import { provideCorelogTesting, recordLocation } from '../../testing';
import { AUTH_TOKEN_KEY, SessionService } from './session.service';

describe('SessionService', () => {
  beforeEach(() => localStorage.clear());

  it('stores the token under the session storage key', () => {
    TestBed.configureTestingModule({ providers: [provideCorelogTesting()] });
    const session = TestBed.inject(SessionService);
    session.startSession('token-1');
    expect(localStorage.getItem('corelog.auth.token')).toBe('token-1');
    expect(session.isAuthenticated()).toBe(true);
    expect(session.token()).toBe('token-1');
  });

  it('expire clears the token and redirects to login with returnUrl', () => {
    const recorder = recordLocation();
    TestBed.configureTestingModule({ providers: [provideCorelogTesting(recorder)] });
    const session = TestBed.inject(SessionService);
    session.startSession('token-1');
    session.expire();
    expect(localStorage.getItem(AUTH_TOKEN_KEY)).toBeNull();
    expect(session.isAuthenticated()).toBe(false);
    expect(recorder.urls[0]).toMatch(/^\/login\?returnUrl=%2F/);
  });

  it('ends the session and goes to login when another tab signs out', () => {
    const recorder = recordLocation();
    TestBed.configureTestingModule({ providers: [provideCorelogTesting(recorder)] });
    const session = TestBed.inject(SessionService);
    session.startSession('token-1');
    localStorage.removeItem(AUTH_TOKEN_KEY);
    window.dispatchEvent(new StorageEvent('storage', { key: AUTH_TOKEN_KEY, newValue: null }));
    expect(session.isAuthenticated()).toBe(false);
    expect(recorder.urls[0]).toMatch(/^\/login\?returnUrl=/);
  });

  it('ends the session when another tab clears all storage', () => {
    const recorder = recordLocation();
    TestBed.configureTestingModule({ providers: [provideCorelogTesting(recorder)] });
    const session = TestBed.inject(SessionService);
    session.startSession('token-1');
    localStorage.clear();
    window.dispatchEvent(new StorageEvent('storage', { key: null }));
    expect(session.isAuthenticated()).toBe(false);
    expect(recorder.urls[0]).toMatch(/^\/login\?returnUrl=/);
  });

  it('follows a token that another tab stores without ending the session', () => {
    const recorder = recordLocation();
    TestBed.configureTestingModule({ providers: [provideCorelogTesting(recorder)] });
    const session = TestBed.inject(SessionService);
    session.startSession('token-1');
    localStorage.setItem(AUTH_TOKEN_KEY, 'token-2');
    window.dispatchEvent(
      new StorageEvent('storage', { key: AUTH_TOKEN_KEY, newValue: 'token-2' }),
    );
    expect(session.token()).toBe('token-2');
    expect(recorder.urls).toEqual([]);
  });

  it('does not redirect a tab that was already signed out', () => {
    const recorder = recordLocation();
    TestBed.configureTestingModule({ providers: [provideCorelogTesting(recorder)] });
    const session = TestBed.inject(SessionService);
    window.dispatchEvent(new StorageEvent('storage', { key: AUTH_TOKEN_KEY, newValue: null }));
    expect(session.isAuthenticated()).toBe(false);
    expect(recorder.urls).toEqual([]);
  });

  it('counts each end of the session', () => {
    TestBed.configureTestingModule({ providers: [provideCorelogTesting()] });
    const session = TestBed.inject(SessionService);
    session.startSession('token-1');
    const before = session.sessionEpoch();
    session.clear();
    expect(session.sessionEpoch()).toBe(before + 1);
    session.startSession('token-2');
    expect(session.sessionEpoch()).toBe(before + 1);
  });
});
