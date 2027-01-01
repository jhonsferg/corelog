import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  Injector,
  afterNextRender,
  effect,
  inject,
  computed,
  signal,
} from '@angular/core';
import {
  AbstractControl,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router } from '@angular/router';
import {
  AuthStore,
  FIRST_NAME_MAX,
  FederationApiService,
  HOME_URL,
  LAST_NAME_MAX,
  LOCATION_ASSIGN,
  LanguageService,
  asApiError,
  identityFieldErrors,
  injectMessages,
  missingConsentSlugs,
  normalizeName,
  passwordMatchValidator,
  personNameValidator,
  revalidateOnPasswordChange,
  safeRedirect,
  type ConsentRef,
  type IdentityField,
  type PhoneValue,
  IDENTITY_ERROR_MESSAGES,
} from '@corelog/core';
import { LegalConsentGroup } from '@corelog/ui/legal-consent-checkbox';
import { PasswordInput } from '@corelog/ui/password-input';
import { PasswordStrength } from '@corelog/ui/password-strength';
import { PhoneInput } from '@corelog/ui/phone-input';
import { Button } from 'primeng/button';
import { catchError, of } from 'rxjs';

import { authErrorMessage } from '../auth-messages';
import { focusFirstInvalid, goAfterAuth } from '../auth-navigation';
import { FederatedButtons } from '../shared/federated-buttons';
import { AuthAlert } from '../shared/auth-alert';
import { AuthControl, AuthField } from '../shared/auth-field';
import { AuthLayout } from '../shared/auth-layout';
import { AuthStepper, type AuthStep } from '../shared/auth-stepper';
import { REGISTER_MESSAGES } from './register-page.messages';

/** Number of steps of the form: data, account and privacy. */
const STEP_COUNT = 3;
const LAST_STEP = STEP_COUNT - 1;

/** Step that holds each field of the form, to send server errors to the step where the person can fix them. */
const STEP_OF_FIELD: Readonly<Record<IdentityField, number>> = {
  firstName: 0,
  lastName: 0,
  phone: 0,
  email: 1,
  password: 1,
  passwordConfirmation: 1,
};

/** Account creation in three steps (data, account, privacy). Signs the new account in on success. */
@Component({
  selector: 'app-register-page',
  imports: [
    ReactiveFormsModule,
    AuthLayout,
    AuthAlert,
    AuthField,
    AuthControl,
    AuthStepper,
    FederatedButtons,
    LegalConsentGroup,
    PasswordInput,
    PasswordStrength,
    PhoneInput,
    Button,
  ],
  templateUrl: './register-page.html',
  styleUrl: './register-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class RegisterPage {
  private readonly auth = inject(AuthStore);
  private readonly router = inject(Router);
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly home = inject(HOME_URL);
  private readonly assign = inject(LOCATION_ASSIGN);
  private readonly destroyRef = inject(DestroyRef);
  private readonly federation = inject(FederationApiService);

  protected readonly returnUrl = inject(ActivatedRoute).snapshot.queryParamMap.get('returnUrl');
  protected readonly loginQuery: Readonly<Record<string, string>> = this.returnUrl
    ? { returnUrl: this.returnUrl }
    : {};
  /** Return path for the provider sign-in; null when the return path is missing or unsafe. */
  protected readonly federatedReturn = safeRedirect(this.returnUrl, '') || null;

  /** Sign-in methods of the server. Null when they could not be read: the form then stays. */
  protected readonly methods = toSignal(
    this.federation.providers().pipe(catchError(() => of(null))),
    { initialValue: null },
  );
  /** Without password sign-in the account is created through a provider only: the form is not shown. */
  protected readonly passwordEnabled = computed(() => this.methods()?.password !== false);
  protected readonly providers = computed(() => this.methods()?.providers ?? []);

  protected readonly t = injectMessages(REGISTER_MESSAGES);
  private readonly identityTexts = injectMessages(IDENTITY_ERROR_MESSAGES);
  private readonly languages = inject(LanguageService);
  protected readonly firstNameMessages = computed(() => ({
    required: this.t().firstNameRequired,
    maxlength: this.t().maxLength(FIRST_NAME_MAX),
    pattern: this.t().nameHint,
  }));
  protected readonly lastNameMessages = computed(() => ({
    required: this.t().lastNameRequired,
    maxlength: this.t().maxLength(LAST_NAME_MAX),
    pattern: this.t().nameHint,
  }));
  protected readonly phoneMessages = computed(() => ({
    required: this.t().phoneRequired,
    phone: this.t().phoneInvalid,
  }));
  protected readonly emailMessages = computed(() => ({
    required: this.t().emailInvalid,
    email: this.t().emailInvalid,
  }));
  protected readonly passwordMessages = computed(() => ({
    required: this.t().passwordMin,
    minlength: this.t().passwordMin,
  }));
  protected readonly confirmationMessages = computed(() => ({
    required: this.t().confirmRequired,
    mismatch: this.t().mismatch,
  }));
  protected readonly passwordHelper = computed(() => this.t().passwordHelper);

  protected readonly form = new FormGroup({
    firstName: new FormControl('', {
      nonNullable: true,
      validators: [personNameValidator(FIRST_NAME_MAX)],
    }),
    lastName: new FormControl('', {
      nonNullable: true,
      validators: [personNameValidator(LAST_NAME_MAX)],
    }),
    phone: new FormControl<PhoneValue | null>(null, { validators: [Validators.required] }),
    email: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email],
    }),
    password: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.minLength(8)],
    }),
    passwordConfirmation: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, passwordMatchValidator('password')],
    }),
    consents: new FormControl<ConsentRef[]>([], { nonNullable: true }),
  });

  /** Live password value for the strength meter. */
  protected readonly password = toSignal(
    this.form.controls.password.valueChanges.pipe(takeUntilDestroyed()),
    { initialValue: '' },
  );

  protected readonly steps = computed<readonly AuthStep[]>(() =>
    this.t().steps.map((label) => ({ label })),
  );
  protected readonly lastStep = LAST_STEP;
  /** Zero-based index of the step being filled. */
  protected readonly step = signal(0);
  protected readonly subtitle = computed(() => this.t().subtitles[this.step()]);
  /** Text read out by the live region each time the step changes. */
  protected readonly announcement = signal('');
  /** Slide direction of the step transition. */
  protected readonly direction = signal<'forward' | 'back'>('forward');
  /** Steps whose "Siguiente" was pressed: their invalid fields show their messages. */
  protected readonly attempted = signal<readonly boolean[]>([false, false, false]);
  protected readonly submitted = computed(() => this.attempted()[LAST_STEP]);
  protected readonly submitting = signal(false);
  protected readonly formError = signal<string | null>(null);
  protected readonly missingConsents = signal<readonly string[]>([]);

  constructor() {
    revalidateOnPasswordChange(this.form, 'password', 'passwordConfirmation', this.destroyRef);
    // The registration page only exists for password sign-up: without it the login page is the place.
    effect(() => {
      if (this.methods()?.password === false) void this.router.navigateByUrl('/login');
    });
  }

  private readonly stepControls: readonly (readonly AbstractControl[])[] = [
    [this.form.controls.firstName, this.form.controls.lastName, this.form.controls.phone],
    [
      this.form.controls.email,
      this.form.controls.password,
      this.form.controls.passwordConfirmation,
    ],
    [this.form.controls.consents],
  ];

  /** Detail the server attached to the field, if any. */
  protected serverError(control: AbstractControl): string | undefined {
    return control.getError('server') ?? undefined;
  }

  /** True once the fields of the step are valid; otherwise shows their messages and focuses the first one. */
  private validateStep(index: number): boolean {
    this.attempted.update((flags) => flags.map((flag, i) => flag || i === index));
    this.formError.set(null);
    this.missingConsents.set([]);
    const controls = this.stepControls[index];
    // Drops server errors from the previous attempt so they do not block the next one.
    controls.forEach((control) => {
      control.markAsTouched();
      control.updateValueAndValidity();
    });
    if (controls.every((control) => control.valid)) return true;
    this.focusIn(index, true);
    return false;
  }

  /** Moves to a step, announces it and puts focus on its first field. */
  protected goTo(index: number): void {
    if (index === this.step() || index < 0 || index > LAST_STEP) return;
    this.direction.set(index > this.step() ? 'forward' : 'back');
    this.step.set(index);
    const texts = this.t();
    this.announcement.set(
      texts.announcement(index + 1, texts.steps.length, texts.steps[index] ?? ''),
    );
    this.focusIn(index, false);
  }

  protected next(): void {
    if (this.validateStep(this.step())) this.goTo(this.step() + 1);
  }

  protected back(): void {
    this.formError.set(null);
    this.goTo(this.step() - 1);
  }

  /** Focus after the step is visible: the first invalid control, or the first control of the step. */
  private focusIn(index: number, invalidOnly: boolean): void {
    afterNextRender(
      () => {
        const root = this.host.nativeElement.querySelector<HTMLElement>(
          `[data-testid="register-step-${index + 1}"]`,
        );
        if (!root) return;
        const invalid = root.querySelector<HTMLElement>('[aria-invalid="true"]');
        if (invalid) {
          invalid.focus();
          return;
        }
        if (!invalidOnly) {
          root.querySelector<HTMLElement>('input:not([disabled]), button:not([disabled])')?.focus();
        }
      },
      { injector: this.injector },
    );
  }

  protected async onSubmit(): Promise<void> {
    if (this.submitting()) return;
    // Enter on the first steps advances; only the last one creates the account.
    if (this.step() < LAST_STEP) {
      this.next();
      return;
    }
    this.formError.set(null);
    this.missingConsents.set([]);
    this.attempted.set([true, true, true]);
    Object.values(this.form.controls).forEach((control) => control.updateValueAndValidity());
    if (this.form.invalid) {
      const first = this.stepControls.findIndex((controls) => controls.some((c) => c.invalid));
      if (first >= 0 && first !== this.step()) this.goTo(first);
      this.focusIn(Math.max(first, 0), true);
      return;
    }

    this.submitting.set(true);
    const value = this.form.getRawValue();
    try {
      await this.auth.register({
        firstName: normalizeName(value.firstName),
        lastName: normalizeName(value.lastName),
        phone: value.phone as PhoneValue,
        email: value.email.trim(),
        password: value.password,
        passwordConfirmation: value.passwordConfirmation,
        locale: 'es',
        consents: value.consents,
      });
      goAfterAuth(safeRedirect(this.returnUrl, this.home), this.router, this.assign);
    } catch (error) {
      this.showFailure(error);
    } finally {
      this.submitting.set(false);
    }
  }

  private showFailure(error: unknown): void {
    const missing = missingConsentSlugs(error);
    if (missing.length > 0) {
      this.missingConsents.set(missing);
      this.formError.set(this.t().consentsFailed);
      this.goTo(LAST_STEP);
      return;
    }
    const fields = identityFieldErrors(error, this.identityTexts());
    const names = Object.keys(fields) as IdentityField[];
    for (const field of names) {
      const control = this.form.get(field);
      control?.setErrors({ ...control.errors, server: fields[field] });
      control?.markAsTouched();
    }
    if (names.length === 0) {
      this.formError.set(
        authErrorMessage(asApiError(error), 'register', this.languages.language()),
      );
      return;
    }
    // The first offending field decides the step the person lands on.
    const target = Math.min(...names.map((field) => STEP_OF_FIELD[field]));
    if (target !== this.step()) this.goTo(target);
    this.focusIn(target, true);
  }
}
