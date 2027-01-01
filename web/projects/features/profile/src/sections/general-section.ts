import { formatDate } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  input,
  LOCALE_ID,
  model,
  output,
  signal,
} from '@angular/core';
import {
  LanguageService,
  NotificationService,
  PeopleApiService,
  ProfileUpdate,
  identityFieldErrors,
  injectMessages,
  profileFieldErrors,
  timezoneOptions,
  User,
  PROFILE_ERROR_MESSAGES,
  IDENTITY_ERROR_MESSAGES,
} from '@corelog/core';
import { Section } from '@corelog/ui/section';
import { ToneTag } from '@corelog/ui/tone-tag';
import { firstValueFrom } from 'rxjs';

import { messageOr } from '../shared/feature-error';
import { ProfileAvatarUploader } from './avatar-uploader';
import { GENERAL_SECTION_MESSAGES } from './general-section.messages';
import { ProfileForm } from './profile-form';

/** General section: photo, account summary, personal data and time zone. */
@Component({
  selector: 'app-profile-general-section',
  imports: [ProfileAvatarUploader, ProfileForm, Section, ToneTag],
  templateUrl: './general-section.html',
  styleUrl: './general-section.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfileGeneralSection {
  private readonly people = inject(PeopleApiService);
  private readonly notifications = inject(NotificationService);
  private readonly languageService = inject(LanguageService);
  private readonly defaultLocale = inject(LOCALE_ID);

  readonly user = input.required<User>();
  /** Emits the account after the profile or the photo changed. */
  readonly userChange = output<User>();
  /** True while the personal data has unsaved edits. */
  readonly dirty = model(false);

  protected readonly t = injectMessages(GENERAL_SECTION_MESSAGES);
  private readonly profileErrorTexts = injectMessages(PROFILE_ERROR_MESSAGES);
  private readonly identityTexts = injectMessages(IDENTITY_ERROR_MESSAGES);
  protected readonly isSaving = signal(false);
  protected readonly shownName = computed(() => this.user().displayName || this.user().name);
  protected readonly roleLabel = computed(() => this.t().roles[this.user().role]);
  protected readonly memberSince = computed(() => {
    const created = this.user().createdAt;
    if (!created) return null;
    const locale = this.languageService.language() === 'en' ? 'en-US' : this.defaultLocale;
    return formatDate(created, this.t().memberSincePattern, locale);
  });
  protected readonly timezones = computed(() => timezoneOptions(this.user().timezone));

  /** Saves the personal data. Field errors are returned to the form; other failures are reported here. */
  protected readonly save = (payload: ProfileUpdate): Promise<void> => this.saveProfile(payload);

  private async saveProfile(payload: ProfileUpdate): Promise<void> {
    this.isSaving.set(true);
    try {
      const saved = await firstValueFrom(this.people.updateMe(payload));
      this.userChange.emit(saved);
      this.notifications.success(this.t().saved);
    } catch (error) {
      if (
        Object.keys(profileFieldErrors(error, this.profileErrorTexts())).length === 0 &&
        Object.keys(identityFieldErrors(error, this.identityTexts())).length === 0
      ) {
        this.notifications.error(messageOr(error, this.t().saveFailed));
      }
      throw error;
    } finally {
      this.isSaving.set(false);
    }
  }
}
