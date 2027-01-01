import { TestBed } from '@angular/core/testing';

import { AUTH_ROUTES } from './auth.routes';

/** Titles follow the current language, so they are read in an injection context. */
function titleOf(title: unknown): string {
  return TestBed.runInInjectionContext(() => (title as () => string)());
}

describe('AUTH_ROUTES', () => {
  it('declares sign-in, registration and invitation routes with Spanish titles', () => {
    expect(AUTH_ROUTES.map((route) => route.path)).toEqual([
      'login',
      'register',
      'forgot-password',
      'reset-password',
      'verify-email',
      'invite/:token',
      'auth/login',
      'auth/callback',
      'auth/complete-profile',
    ]);
    const titled = AUTH_ROUTES.filter((route) => route.title !== undefined);
    expect(titled.map((route) => titleOf(route.title))).toEqual([
      'Iniciar sesión',
      'Crear cuenta',
      'Recuperar contraseña',
      'Nueva contraseña',
      'Verificar correo',
      'Invitación',
      'Iniciando sesión',
      'Completar perfil',
    ]);
  });

  it('sends the provider sign-in address /auth/login to the sign-in page', () => {
    expect(AUTH_ROUTES.find((route) => route.path === 'auth/login')?.redirectTo).toBe('login');
  });

  it('lazy-loads each page component', async () => {
    for (const route of AUTH_ROUTES.filter((item) => item.redirectTo === undefined)) {
      expect(route.loadComponent).toBeDefined();
      const component = await route.loadComponent?.();
      expect(component).toBeDefined();
    }
  });
});
