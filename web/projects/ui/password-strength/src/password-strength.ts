import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { injectMessages, scorePassword } from '@corelog/core';

import { PASSWORD_STRENGTH_MESSAGES } from './password-strength.messages';

/** Four-segment strength meter. The text is announced politely; colors come from tokens via data-level. */
@Component({
  selector: 'app-password-strength',
  templateUrl: './password-strength.html',
  styleUrl: './password-strength.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PasswordStrength {
  readonly password = input('');
  /** One line: the meter and its text side by side, for forms with little vertical room. */
  readonly compact = input(false);

  protected readonly t = injectMessages(PASSWORD_STRENGTH_MESSAGES);
  protected readonly segments = [1, 2, 3, 4];
  protected readonly level = computed(() => scorePassword(this.password()));
  protected readonly message = computed(() => {
    const label = this.t().levels[this.level()];
    return label ? this.t().strength(label) : '';
  });
}
