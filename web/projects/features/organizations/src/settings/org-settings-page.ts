import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  Signal,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { AbstractControl, ReactiveFormsModule } from '@angular/forms';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Message } from 'primeng/message';
import { Textarea } from 'primeng/textarea';
import { map } from 'rxjs';
import {
  NotificationService,
  OrganizationAdminStore,
  OrganizationStore,
  canEditOrgSettings,
  canUseOwnerDangerZone,
  injectMessages,
  timezoneOptions,
  warnBeforeUnload,
  type UnsavedChangesAware,
  type OrgWhoCan,
  type OrgDefaultVisibility,
} from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { FieldRow, FieldControl } from '@corelog/ui/field-row';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader } from '@corelog/ui/page-header';
import { Section } from '@corelog/ui/section';
import { SelectField, SelectFieldOption } from '@corelog/ui/select-field';

import { ADMIN_ERROR_MESSAGES } from '../shared/admin-error.messages';
import { adminErrorMessage } from '../shared/admin-error-message';
import { fieldMessage } from '../shared/field-message';
import { OrgDangerZone } from './org-danger-zone';
import { OrgLogoField } from './org-logo-field';
import { ORG_SETTINGS_PAGE_MESSAGES } from './org-settings-page.messages';
import { PolicyChoice, PolicyChoiceOption } from './policy-choice';
import {
  SettingsFormValues,
  applySettingsServerErrors,
  createSettingsForm,
  settingsFieldErrors,
  settingsPatchOf,
  settingsValuesOf,
} from './settings-form';

const BLANK_VALUES: SettingsFormValues = {
  name: '',
  description: '',
  whoCanCreateProjects: 'members',
  whoCanCreateTeams: 'members',
  defaultProjectVisibility: 'open',
  hoursPerDay: 8,
  daysPerWeek: 5,
  timezone: 'UTC',
};

/** Settings of the active organization. Owners and admins edit; other roles read. */
@Component({
  selector: 'app-org-settings-page',
  imports: [
    Button,
    ReactiveFormsModule,
    InputText,
    Message,
    Textarea,
    EmptyState,
    FieldRow,
    FieldControl,
    PageContainer,
    PageHeader,
    Section,
    OrgDangerZone,
    OrgLogoField,
    PolicyChoice,
    SelectField,
  ],
  templateUrl: './org-settings-page.html',
  styleUrl: './org-settings-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OrgSettingsPage implements UnsavedChangesAware {
  private readonly orgs = inject(OrganizationStore);
  private readonly admin = inject(OrganizationAdminStore);
  private readonly notify = inject(NotificationService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly t = injectMessages(ORG_SETTINGS_PAGE_MESSAGES);
  private readonly adminTexts = injectMessages(ADMIN_ERROR_MESSAGES);

  protected readonly whoOptions = computed<readonly PolicyChoiceOption[]>(() => [
    {
      value: 'members' satisfies OrgWhoCan,
      label: this.t().membersLabel,
      hint: this.t().membersHint,
    },
    {
      value: 'admins' satisfies OrgWhoCan,
      label: this.t().adminsLabel,
      hint: this.t().adminsHint,
    },
  ]);
  protected readonly visibilityOptions = computed<
    readonly (SelectFieldOption & { value: OrgDefaultVisibility })[]
  >(() => [
    { value: 'open', label: this.t().openLabel },
    { value: 'private', label: this.t().privateLabel },
  ]);

  protected readonly org = this.orgs.currentOrg;
  protected readonly role = this.orgs.currentRole;
  protected readonly canEdit = computed(() => canEditOrgSettings(this.role()));
  protected readonly ownerView = computed(() => canUseOwnerDangerZone(this.role()));
  protected readonly members = this.admin.members;
  protected readonly logoUrl = this.admin.logoUrl;
  protected readonly saving = signal(false);

  protected readonly form = createSettingsForm(BLANK_VALUES);
  protected readonly timezones = computed(() =>
    timezoneOptions(this.org()?.settings.timezone).map((zone) => ({ label: zone, value: zone })),
  );

  private readonly formDirty = toSignal(this.form.events.pipe(map(() => this.form.dirty)), {
    initialValue: false,
  });

  /** True while the form holds edits that have not been saved (read by the unsaved-changes guard). */
  readonly dirty: Signal<boolean> = this.formDirty;
  protected readonly dirtyAndEditable = computed(() => this.formDirty() && this.canEdit());

  private readonly versionKey = computed(() => {
    const current = this.org();
    return current ? `${current.id}|${current.updatedAt}` : null;
  });
  private readonly logoKey = computed(() => {
    const current = this.org();
    return current ? `${current.id}|${current.hasLogo}` : null;
  });

  constructor() {
    warnBeforeUnload(this.dirty);

    // A new organization or a refreshed `updatedAt` resets the form to the stored values.
    effect(() => {
      this.versionKey();
      untracked(() => {
        const current = this.org();
        if (current) this.form.reset(settingsValuesOf(current));
      });
    });

    effect(() => {
      const enabled = this.canEdit();
      untracked(() => {
        if (enabled) this.form.enable({ emitEvent: false });
        else this.form.disable({ emitEvent: false });
      });
    });

    effect(() => {
      this.logoKey();
      untracked(() => {
        const current = this.org();
        if (current) this.admin.loadLogo(current.id, current.hasLogo);
      });
    });

    effect(() => {
      this.logoKey();
      untracked(() => {
        const current = this.org();
        if (current && this.ownerView()) this.admin.fetchMembers(current.id);
      });
    });
  }

  /** Shows a rule message once the control is touched (blur or submit). */
  protected errorOf(control: AbstractControl): string | undefined {
    if (!control.touched) return undefined;
    const message = fieldMessage(control);
    if (message === null) return undefined;
    // Rule failures carry their message key; server messages are shown as the API sent them.
    const rules: Readonly<Record<string, string>> = this.t().rules;
    return rules[message] ?? message;
  }

  protected save(): void {
    const current = this.org();
    if (!current || !this.canEdit()) return;
    this.form.markAllAsTouched();
    if (this.form.invalid) return;

    this.saving.set(true);
    this.admin
      .updateOrganization(current.id, settingsPatchOf(this.form.getRawValue()))
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.saving.set(false);
          this.orgs.fetchOrgs();
          this.notify.success(this.t().saved);
        },
        error: (error: unknown) => {
          this.saving.set(false);
          const fieldErrors = settingsFieldErrors(error);
          if (Object.keys(fieldErrors).length === 0) {
            this.notify.error(
              adminErrorMessage(error, this.t().saveFallback, this.adminTexts()),
            );
          }
          applySettingsServerErrors(this.form, fieldErrors);
        },
      });
  }

  protected discard(): void {
    const current = this.org();
    if (current) this.form.reset(settingsValuesOf(current));
  }
}
