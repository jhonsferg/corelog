import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  input,
  signal,
} from '@angular/core';
import {
  AbstractControl,
  Validators,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  ValidationErrors,
} from '@angular/forms';
import {
  ChangePasswordPayload,
  injectMessages,
  passwordMatchValidator,
  revalidateOnPasswordChange,
} from '@corelog/core';
import { FieldRow } from '@corelog/ui/field-row';
import { PasswordInput } from '@corelog/ui/password-input';
import { PasswordStrength } from '@corelog/ui/password-strength';
import { Button } from 'primeng/button';

import { PASSWORD_FORM_MESSAGES } from './password-form.messages';

const MIN_NEW_PASSWORD_LENGTH = 8;

// The validators flag the error; the template maps the flag to the text of the current language.
function requiredCurrent(control: AbstractControl<string>): ValidationErrors | null {
  return control.value ? null : { invalid: true };
}

function minimumNew(control: AbstractControl<string>): ValidationErrors | null {
  return control.value.length >= MIN_NEW_PASSWORD_LENGTH ? null : { invalid: true };
}

/** Password change form. The form is cleared after a successful change and keeps its values after a failure. */
@Component({
  selector: 'app-profile-password-form',
  imports: [Button, FieldRow, PasswordInput, PasswordStrength, ReactiveFormsModule],
  templateUrl: './password-form.html',
  styleUrl: './password-form.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfilePasswordForm {
  readonly isSubmitting = input(false);
  /** Rejects when the change fails; the caller reports the failure. */
  readonly save = input.required<(payload: ChangePasswordPayload) => Promise<void>>();

  protected readonly t = injectMessages(PASSWORD_FORM_MESSAGES);

  protected readonly form = new FormGroup({
    currentPassword: new FormControl('', { nonNullable: true, validators: [requiredCurrent] }),
    newPassword: new FormControl('', { nonNullable: true, validators: [minimumNew] }),
    newPasswordConfirmation: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, passwordMatchValidator('newPassword')],
    }),
  });

  protected readonly currentMessages = computed(() => ({ invalid: this.t().currentRequired }));
  protected readonly newMessages = computed(() => ({ invalid: this.t().newMinimum }));
  protected readonly confirmationMessages = computed(() => ({
    required: this.t().confirmRequired,
    mismatch: this.t().mismatch,
  }));

  constructor() {
    revalidateOnPasswordChange(
      this.form,
      'newPassword',
      'newPasswordConfirmation',
      inject(DestroyRef),
    );
  }

  /** True after the first submit: errors of untouched fields become visible. */
  protected readonly submitted = signal(false);

  protected async submit(): Promise<void> {
    this.submitted.set(true);
    this.form.updateValueAndValidity();
    if (this.form.invalid) return;

    try {
      await this.save()(this.form.getRawValue());
      this.form.reset({ currentPassword: '', newPassword: '', newPasswordConfirmation: '' });
      this.submitted.set(false);
    } catch {
      // The caller has reported the failure; the values stay for another try.
    }
  }
}
