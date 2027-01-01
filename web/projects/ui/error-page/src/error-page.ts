import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { injectMessages } from '@corelog/core';
import { EmptyIllustration, type StateImage } from '@corelog/ui/empty-illustration';
import { Button } from 'primeng/button';

import { ERROR_PAGE_MESSAGES } from './error-page.messages';

export type ErrorPageVariant = 403 | 404 | 500;

/** Photograph of each variant. */
const IMAGES: Record<ErrorPageVariant, StateImage> = {
  403: 'error-403',
  404: 'error-404',
  500: 'error-500',
};

/**
 * Full-page error for 403, 404 and 500, with a link back home and, for 500 only,
 * an optional retry action (shown when `canRetry` is true and `retry` is bound).
 */
@Component({
  selector: 'app-error-page',
  imports: [Button, RouterLink, EmptyIllustration],
  templateUrl: './error-page.html',
  styleUrl: './error-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ErrorPage {
  protected readonly t = injectMessages(ERROR_PAGE_MESSAGES);

  readonly variant = input.required<ErrorPageVariant>();
  /** Replaces the default Spanish title for the variant. */
  readonly title = input<string>();
  /** Replaces the default Spanish description for the variant. */
  readonly description = input<string>();
  /** Enables the "Reintentar" action, which exists on the 500 variant only. */
  readonly canRetry = input(false);
  /** Draws the message inside a bordered surface that fills the page area (for pages with a header). */
  readonly framed = input(false);
  /** Replaces the photograph of the variant, for example `maintenance`. */
  readonly image = input<StateImage>();
  readonly retry = output<void>();

  protected readonly copy = computed(() => this.t().copy[this.variant()]);
  protected readonly art = computed(() => this.image() ?? IMAGES[this.variant()]);
}
