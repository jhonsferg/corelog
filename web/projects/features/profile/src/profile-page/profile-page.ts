import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute } from '@angular/router';
import { AuthStore, User, injectMessages, warnBeforeUnload } from '@corelog/core';
import { ApiTokensSection } from '@corelog/ui/api-tokens';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader } from '@corelog/ui/page-header';
import { map } from 'rxjs';

import { ProfileAppearanceSection } from '../sections/appearance-section';
import { ProfileGeneralSection } from '../sections/general-section';
import { ProfileNotificationsSection } from '../sections/notifications-section';
import { ProfilePrivacySection } from '../sections/privacy-section';
import { ProfileSecuritySection } from '../sections/security-section';
import { PROFILE_PAGE_MESSAGES } from './profile-page.messages';

type SectionKey = 'general' | 'security' | 'notifications' | 'appearance' | 'privacy' | 'tokens';

const SECTION_KEYS: readonly SectionKey[] = [
  'general',
  'security',
  'notifications',
  'appearance',
  'tokens',
  'privacy',
];

function sectionOf(value: string | null): SectionKey {
  return value !== null && (SECTION_KEYS as readonly string[]).includes(value)
    ? (value as SectionKey)
    : 'general';
}

/** Profile page: shows the section of /profile/:section (general when no section is given). */
@Component({
  selector: 'app-profile-page',
  imports: [
    ApiTokensSection,
    PageContainer,
    PageHeader,
    ProfileAppearanceSection,
    ProfileGeneralSection,
    ProfileNotificationsSection,
    ProfilePrivacySection,
    ProfileSecuritySection,
  ],
  templateUrl: './profile-page.html',
  styleUrl: './profile-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfilePage {
  private readonly auth = inject(AuthStore);
  private readonly route = inject(ActivatedRoute);

  /** Section parameter of the route; null when the route has none (the general section). */
  private readonly sectionParam = toSignal(
    this.route.paramMap.pipe(map((params) => params.get('section'))),
    { initialValue: this.route.snapshot.paramMap.get('section') },
  );

  protected readonly t = injectMessages(PROFILE_PAGE_MESSAGES);
  protected readonly section = computed(() => sectionOf(this.sectionParam()));
  /** Title and description of the shown section, in the interface language. */
  protected readonly meta = computed(() => this.t().sections[this.section()]);
  protected readonly user = this.auth.user;

  /** Unsaved edits in the general section. Only relevant while that section is shown. */
  protected readonly generalDirty = signal(false);
  /** Read by the unsaved changes guard of the profile routes. */
  readonly dirty = computed(() => this.section() === 'general' && this.generalDirty());

  constructor() {
    warnBeforeUnload(this.dirty);
  }

  /** A section saved the profile or the photo: the signed-in account is updated in the store. */
  protected onUserChange(user: User): void {
    this.auth.setUser(user);
  }
}
