import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  inject,
  output,
  signal,
} from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Message } from 'primeng/message';
import {
  OrganizationStore,
  applyServerErrors,
  asApiError,
  injectMessages,
  isValidOrgSlug,
  orgCreateErrorMessage,
  slugFromName,
  ORG_CREATE_ERROR_MESSAGES,
} from '@corelog/core';
import { FieldControl, FieldRow } from '@corelog/ui/field-row';

import { fieldMessage, ruleOf } from '../shared/field-message';
import { ORG_FORM_STEP_MESSAGES } from './org-form-step.messages';

/** Wizard step 2: name and slug of the new organization, with live slug validation and server errors. */
@Component({
  selector: 'app-org-form-step',
  imports: [Button, InputText, Message, FieldRow, FieldControl, ReactiveFormsModule],
  templateUrl: './org-form-step.html',
  styleUrl: './org-form-step.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OrgFormStep {
  private readonly orgs = inject(OrganizationStore);
  private readonly destroyRef = inject(DestroyRef);

  /** The organization was created and is now the active one. */
  readonly created = output<void>();
  /** Back to the choice step. */
  readonly back = output<void>();

  protected readonly t = injectMessages(ORG_FORM_STEP_MESSAGES);
  private readonly createErrorTexts = injectMessages(ORG_CREATE_ERROR_MESSAGES);
  protected readonly submitting = signal(false);
  protected readonly formError = signal<string | null>(null);
  protected readonly submitted = signal(false);
  private slugEdited = false;
  private deriving = false;

  protected readonly form = new FormGroup({
    name: new FormControl('', {
      nonNullable: true,
      validators: [
        ruleOf(
          (value) => typeof value === 'string' && value.trim().length > 0,
          this.t().nameRequired,
        ),
        ruleOf((value) => String(value ?? '').length <= 120, this.t().nameMax),
      ],
    }),
    slug: new FormControl('', {
      nonNullable: true,
      validators: [
        ruleOf((value) => typeof value === 'string' && isValidOrgSlug(value), this.t().slugRule),
        Validators.required,
      ],
    }),
  });

  constructor() {
    // Derived slug: follows the name until the user edits the slug by hand.
    this.form.controls.name.valueChanges
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((name) => {
        if (!this.slugEdited) {
          this.deriving = true;
          this.form.controls.slug.setValue(slugFromName(name));
          this.deriving = false;
        }
      });

    this.form.controls.slug.valueChanges
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((value) => {
        if (!this.deriving) this.slugEdited = true;
        const lower = value.toLowerCase();
        if (lower !== value) this.form.controls.slug.setValue(lower);
      });
  }

  /** Live slug for the preview line. */
  protected readonly slug = toSignal(this.form.controls.slug.valueChanges, { initialValue: '' });

  /** Message under a field: the server or rule message once the field is dirty or the form was submitted. */
  protected errorOf(control: FormControl<string>): string | undefined {
    if (!control.dirty && !control.touched && !this.submitted()) return undefined;
    return fieldMessage(control) ?? undefined;
  }

  protected submit(): void {
    this.submitted.set(true);
    this.form.markAllAsTouched();
    if (this.form.invalid) return;

    this.formError.set(null);
    this.submitting.set(true);
    const values = this.form.getRawValue();
    this.orgs
      .createOrg({ name: values.name.trim(), slug: values.slug })
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.submitting.set(false);
          this.created.emit();
        },
        error: (error: unknown) => {
          this.submitting.set(false);
          const apiError = asApiError(error);
          if (applyServerErrors(this.form, apiError)) return;
          if (apiError.code === 'org.slug_taken') {
            this.form.controls.slug.setErrors({ server: this.t().slugTaken });
            return;
          }
          if (apiError.code === 'org.slug_reserved') {
            this.form.controls.slug.setErrors({ server: this.t().slugReserved });
            return;
          }
          this.formError.set(orgCreateErrorMessage(error, this.createErrorTexts()));
        },
      });
  }
}
