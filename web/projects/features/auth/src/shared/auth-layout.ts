import { DOCUMENT, NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  input,
  signal,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import { ThemeService, injectMessages } from '@corelog/core';
import { FloatingControls } from '@corelog/ui/floating-controls';
import { HeroCarousel } from '@corelog/ui/hero-carousel';
import { LegalDocumentDialog } from '@corelog/ui/legal-document-dialog';

import { AUTH_LOGO } from './auth-brand';
import { AUTH_HERO, type AuthHeroVariant } from './auth-hero';
import { AUTH_LAYOUT_MESSAGES } from './auth-layout.messages';

let nextLayoutId = 0;

/** Footer links; each opens the current version of the document in a modal without accepting anything. */
const LEGAL_SLUGS: readonly {
  readonly slug: string;
  readonly key: keyof typeof AUTH_LAYOUT_MESSAGES.es;
}[] = [
  { slug: 'privacy_policy', key: 'privacy' },
  { slug: 'data_processing', key: 'personalData' },
  { slug: 'terms_of_use', key: 'terms' },
  { slug: 'cookies', key: 'cookies' },
];

/** Id of the main landmark; the skip link points here. */
export const AUTH_MAIN_ID = 'auth-main';

/** Phones: no hero photograph, a full-bleed background behind the form. */
const PHONE_QUERY = '(max-width: 720px)';

/** Background of the phone layout. */
export const AUTH_MOBILE_BACKGROUND = '/images/auth/auth-mobile-bg.webp';

/**
 * Shared template for the access screens: dark by default and light when the visitor chose it (a floating button
 * switches the app theme; another one, above it, switches the language), two panels that fill the viewport: a photo hero
 * (carousel, headline and subtitle) beside the form. On tablets the hero becomes a strip above the form; on
 * phones the hero is dropped and a background image goes behind the form instead. The optional switch link
 * ("already have an account?") is rendered under the form.
 */
@Component({
  selector: 'app-auth-layout',
  imports: [NgTemplateOutlet, RouterLink, HeroCarousel, LegalDocumentDialog, FloatingControls],
  host: { '[attr.data-auth-theme]': 'authTheme()' },
  templateUrl: './auth-layout.html',
  styleUrl: './auth-layout.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AuthLayout {
  readonly title = input.required<string>();
  readonly subtitle = input<string | null>(null);
  /** Photographs and copy of the hero. */
  readonly variant = input<AuthHeroVariant>('login');
  /** Text before the switch link, for example "¿No tienes cuenta?". */
  readonly switchText = input<string | null>(null);
  readonly switchLabel = input<string | null>(null);
  readonly switchPath = input<string | null>(null);
  /** Multi-step forms: the form fills the card from the top instead of being centered. */
  readonly fill = input(false);
  readonly switchQuery = input<Readonly<Record<string, string>>>({});

  protected readonly mainId = AUTH_MAIN_ID;
  protected readonly titleId = `auth-title-${nextLayoutId++}`;
  protected readonly logo = AUTH_LOGO;
  protected readonly mobileBackground = AUTH_MOBILE_BACKGROUND;
  protected readonly t = injectMessages(AUTH_LAYOUT_MESSAGES);
  private readonly heroTexts = injectMessages(AUTH_HERO);
  protected readonly hero = computed(() => this.heroTexts()[this.variant()]);
  private readonly theme = inject(ThemeService);
  /** Dark unless the visitor chose the light theme (a stored preference wins; none means dark). */
  protected readonly authTheme = computed(() =>
    this.theme.hasPreference() && this.theme.resolved() === 'light' ? 'light' : 'dark',
  );
  protected readonly phone = signal(false);
  protected readonly legalLinks = computed(() =>
    LEGAL_SLUGS.map((link) => ({ slug: link.slug, label: this.t()[link.key] })),
  );
  /** Slug of the legal document open in the modal; null while closed. */
  protected readonly reading = signal<string | null>(null);

  constructor() {
    const query = inject(DOCUMENT).defaultView?.matchMedia?.(PHONE_QUERY);
    if (query) {
      this.phone.set(query.matches);
      const listener = (event: MediaQueryListEvent): void => this.phone.set(event.matches);
      query.addEventListener?.('change', listener);
      inject(DestroyRef).onDestroy(() => query.removeEventListener?.('change', listener));
    }
  }
}
