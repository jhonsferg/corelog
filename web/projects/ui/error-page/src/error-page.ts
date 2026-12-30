import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { EmptyIllustration, type StateImage } from '@corelog/ui/empty-illustration';
import { Button } from 'primeng/button';

export type ErrorPageVariant = 403 | 404 | 500;

type VariantCopy = {
  readonly title: string;
  readonly description: string;
  /** Photograph shown above the text. */
  readonly image: StateImage;
};

const COPY: Record<ErrorPageVariant, VariantCopy> = {
  403: {
    title: 'You do not have access to this page',
    description:
      'Your account does not have permission to see this content. Ask an organization administrator for access.',
    image: 'error-403',
  },
  404: {
    title: 'We could not find this page',
    description: 'The address does not exist or the content has been moved or deleted.',
    image: 'error-404',
  },
  500: {
    title: 'Something went wrong',
    description: 'This page could not be loaded. Try again or go back home.',
    image: 'error-500',
  },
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
  readonly variant = input.required<ErrorPageVariant>();
  /** Replaces the default Spanish title for the variant. */
  readonly title = input<string>();
  /** Replaces the default Spanish description for the variant. */
  readonly description = input<string>();
  /** Enables the "Retry" action, which exists on the 500 variant only. */
  readonly canRetry = input(false);
  /** Draws the message inside a bordered surface that fills the page area (for pages with a header). */
  readonly framed = input(false);
  /** Replaces the photograph of the variant, for example `maintenance`. */
  readonly image = input<StateImage>();
  readonly retry = output<void>();

  protected readonly copy = computed(() => COPY[this.variant()]);
  protected readonly art = computed(() => this.image() ?? this.copy().image);
}
