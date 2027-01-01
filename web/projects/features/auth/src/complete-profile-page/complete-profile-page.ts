import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  inject,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { AbstractControl, FormControl, FormGroup, ReactiveFormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import {
  AuthStore,
  FIRST_NAME_MAX,
  FederationApiService,
  HOME_URL,
  IDENTITY_ERROR_MESSAGES,
  LAST_NAME_MAX,
  LOCATION_ASSIGN,
  LanguageService,
  asApiError,
  identityFieldErrors,
  injectMessages,
  missingConsentSlugs,
  normalizeName,
  personNameValidator,
  type ConsentRef,
  type FederatedSignup,
  type IdentityField,
  type PhoneValue,
} from '@corelog/core';
import { LegalConsentGroup } from '@corelog/ui/legal-consent-checkbox';
import { PhoneInput } from '@corelog/ui/phone-input';
import { Button } from 'primeng/button';

import { authErrorMessage } from '../auth-messages';
import { focusFirstInvalid, goAfterAuth } from '../auth-navigation';
import { AuthAlert } from '../shared/auth-alert';
import { AuthControl, AuthField } from '../shared/auth-field';
import { AuthLayout } from '../shared/auth-layout';
import { COMPLETE_PROFILE_MESSAGES } from './complete-profile-page.messages';

/**
 * Second screen of a provider sign-up: the names come from the provider and can be corrected, the phone is
 * optional and the legal documents are accepted as on registration. Signs the new account in on success.
 */
@Component({
  selector: 'app-complete-profile-page',
  imports: [
    ReactiveFormsModule,
    AuthLayout,
    AuthAlert,
    AuthField,
    AuthControl,
    LegalConsentGroup,
    PhoneInput,
    Button,
    RouterLink,
  ],
  templateUrl: './complete-profile-page.html',
  styleUrl: './complete-profile-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CompleteProfilePage {
  private readonly auth = inject(AuthStore);
  private readonly federation = inject(FederationApiService);
  private readonly router = inject(Router);
  private readonly home = inject(HOME_URL);
  private readonly assign = inject(LOCATION_ASSIGN);
  private readonly destroyRef = inject(DestroyRef);
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  protected readonly t = injectMessages(COMPLETE_PROFILE_MESSAGES);
  private readonly identityTexts = injectMessages(IDENTITY_ERROR_MESSAGES);
  private readonly languages = inject(LanguageService);

  /** Provider data of the waiting account; null while it loads. */
  protected readonly signup = signal<FederatedSignup | null>(null);
  protected readonly loadFailed = signal(false);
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
  protected readonly phoneMessages = computed(() => ({ phone: this.t().phoneInvalid }));

  protected readonly form = new FormGroup({
    firstName: new FormControl('', {
      nonNullable: true,
      validators: [personNameValidator(FIRST_NAME_MAX)],
    }),
    lastName: new FormControl('', {
      nonNullable: true,
      validators: [personNameValidator(LAST_NAME_MAX)],
    }),
    // Optional: an empty phone is simply not sent.
    phone: new FormControl<PhoneValue | null>(null),
    consents: new FormControl<ConsentRef[]>([], { nonNullable: true }),
  });

  protected readonly submitted = signal(false);
  protected readonly submitting = signal(false);
  protected readonly formError = signal<string | null>(null);
  protected readonly missingConsents = signal<readonly string[]>([]);

  constructor() {
    this.federation
      .signupProfile()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (profile) => {
          this.signup.set(profile);
          this.form.patchValue({ firstName: profile.firstName, lastName: profile.lastName });
        },
        error: () => this.loadFailed.set(true),
      });
  }

  /** Detail the server attached to the field, if any. */
  protected serverError(control: AbstractControl): string | undefined {
    return control.getError('server') ?? undefined;
  }

  protected async onSubmit(): Promise<void> {
    if (this.submitting() || !this.signup()) return;
    this.submitted.set(true);
    this.formError.set(null);
    this.missingConsents.set([]);
    // Drops server errors from the previous attempt so they do not block the next one.
    Object.values(this.form.controls).forEach((control) => control.updateValueAndValidity());
    if (this.form.invalid) {
      afterNextRender(() => focusFirstInvalid(this.host.nativeElement), {
        injector: this.injector,
      });
      return;
    }

    this.submitting.set(true);
    const value = this.form.getRawValue();
    try {
      await this.auth.completeFederatedSignup({
        firstName: normalizeName(value.firstName),
        lastName: normalizeName(value.lastName),
        ...(value.phone ? { phone: value.phone } : {}),
        locale: 'es',
        consents: value.consents,
      });
      goAfterAuth(this.home, this.router, this.assign);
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
    }
  }
}
