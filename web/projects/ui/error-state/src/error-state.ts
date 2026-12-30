import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { EmptyIllustration, type StateImage } from '@corelog/ui/empty-illustration';
import { Button } from 'primeng/button';

interface StateCopy {
  readonly icon: string;
  readonly title: string;
  readonly description: string;
}

const NETWORK_COPY: StateCopy = {
  icon: 'pi pi-wifi',
  title: 'No connection',
  description: 'We could not reach the server. Check your connection and try again.',
};

const FORBIDDEN_COPY: StateCopy = {
  icon: 'pi pi-lock',
  title: 'You do not have access to this content',
  description: 'Your account does not have permission to see it. Ask an administrator for access.',
};

const NOT_FOUND_COPY: StateCopy = {
  icon: 'pi pi-search',
  title: 'We could not find what you are looking for',
  description: 'It may have been moved or deleted.',
};

const SERVER_COPY: StateCopy = {
  icon: 'pi pi-exclamation-triangle',
  title: 'Something went wrong',
  description: 'We had a problem loading the information. Try again in a few minutes.',
};

const DEFAULT_COPY: StateCopy = {
  icon: 'pi pi-exclamation-circle',
  title: 'The information could not be loaded',
  description: 'Try again. If the problem continues, tell an administrator.',
};

/** Wording of transport and runtime failures, which means nothing to a person. */
const TECHNICAL_MESSAGE =
  /\b(internal server error|bad gateway|service unavailable|gateway timeout|http failure|request failed|failed to fetch|unknown error|unexpected token)\b/i;

/** True when the text is a technical failure message, so it must not reach users. */
export function isTechnicalMessage(text: string): boolean {
  return TECHNICAL_MESSAGE.test(text);
}

function copyForStatus(status: number | null | undefined): StateCopy | null {
  if (status === undefined || status === null) {
    return null;
  }
  if (status === 0) {
    return NETWORK_COPY;
  }
  if (status === 401 || status === 403) {
    return FORBIDDEN_COPY;
  }
  if (status === 404) {
    return NOT_FOUND_COPY;
  }
  return status >= 500 ? SERVER_COPY : null;
}

/**
 * Load error with a retry action. The host uses role alert so screen readers announce it.
 * The copy depends on the HTTP `status` (0 means no connection). A `message` from the caller is shown
 * as helper text; technical failure messages are replaced by friendly copy.
 * The retry button is shown only when `canRetry` is true and the `retry` output is bound.
 */
@Component({
  selector: 'app-error-state',
  imports: [Button, EmptyIllustration],
  templateUrl: './error-state.html',
  styleUrl: './error-state.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ErrorState {
  /** Replaces the title chosen from the status. */
  readonly title = input<string>();
  readonly message = input<string>();
  /** HTTP status of the failure, when known. */
  readonly status = input<number | null>();
  /** State photograph shown instead of the icon, for page-level errors. */
  readonly image = input<StateImage>();
  readonly canRetry = input(false);
  readonly retry = output<void>();

  private readonly copy = computed(() => copyForStatus(this.status()) ?? DEFAULT_COPY);

  protected readonly icon = computed(() => this.copy().icon);
  protected readonly heading = computed(() => this.title() ?? this.copy().title);
  protected readonly helper = computed(() => {
    const message = this.message()?.trim();
    if (message && !isTechnicalMessage(message)) {
      return message;
    }
    return this.copy().description;
  });
}
