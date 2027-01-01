import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, convertToParamMap, provideRouter } from '@angular/router';
import { AuthStore, HOME_URL, LOCATION_ASSIGN } from '@corelog/core';
import { vi } from 'vitest';

import { AuthCallbackPage } from './auth-callback-page';

interface Setup {
  fixture: ComponentFixture<AuthCallbackPage>;
  el: HTMLElement;
  assign: ReturnType<typeof vi.fn<(url: string) => void>>;
  resume: ReturnType<typeof vi.fn<() => Promise<void>>>;
}

function setup(
  query: Record<string, string> = {},
  resume: () => Promise<void> = () => Promise.resolve(),
): Setup {
  const resumeSpy = vi.fn<() => Promise<void>>(resume);
  const assign = vi.fn<(url: string) => void>();
  TestBed.configureTestingModule({
    imports: [AuthCallbackPage],
    providers: [
      provideRouter([]),
      {
        provide: ActivatedRoute,
        useValue: { snapshot: { queryParamMap: convertToParamMap(query) } },
      },
      { provide: AuthStore, useValue: { resumeFromRefreshCookie: resumeSpy } },
      { provide: LOCATION_ASSIGN, useValue: assign },
      { provide: HOME_URL, useValue: '/workspace/' },
    ],
  });
  vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
  const fixture = TestBed.createComponent(AuthCallbackPage);
  fixture.detectChanges();
  return { fixture, el: fixture.nativeElement as HTMLElement, assign, resume: resumeSpy };
}

async function settle(fixture: ComponentFixture<AuthCallbackPage>): Promise<void> {
  await fixture.whenStable();
  fixture.detectChanges();
}

describe('AuthCallbackPage', () => {
  it('restores the session and moves to the in-app path the sign-in started from', async () => {
    const { fixture, assign, resume } = setup({ redirect_to: '/workspace/issues' });
    await settle(fixture);
    expect(resume).toHaveBeenCalledTimes(1);
    expect(assign).toHaveBeenCalledWith('/workspace/issues');
  });

  it('sends an external return path to the home page', async () => {
    const { fixture, assign } = setup({ redirect_to: 'https://evil.example' });
    await settle(fixture);
    expect(assign).toHaveBeenCalledWith('/workspace/');
  });

  it('shows that the session could not be opened when the cookie is refused', async () => {
    const { fixture, el, assign } = setup({}, () => Promise.reject(new Error('refused')));
    await settle(fixture);
    expect(assign).not.toHaveBeenCalled();
    expect(el.textContent).toContain('No pudimos abrir tu sesión');
    expect(el.querySelector('.auth-callback-page__link')?.getAttribute('href')).toBe('/login');
  });
});
