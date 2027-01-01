import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import {
  AuthStore,
  AvatarUrlService,
  LOCATION_ASSIGN,
  LOGIN_URL,
  type AvatarUrlWatch,
  ThemeService,
  UiPreferencesService,
  injectMessages,
  type ThemeMode,
} from '@corelog/core';
import { Avatar } from '@corelog/ui/avatar';
import { LanguageSwitch } from '@corelog/ui/language-switch';
import { AppTooltip } from '@corelog/ui/tooltip';

import { DropdownMenu } from './dropdown-menu';
import { ShellIcon, type ShellIconName } from './shell-icon';
import { USER_MENU_MESSAGES } from './user-menu.messages';

interface ThemeChoice {
  readonly mode: ThemeMode;
  readonly icon: ShellIconName;
}

const THEME_CHOICES: readonly ThemeChoice[] = [
  { mode: 'light', icon: 'sun' },
  { mode: 'dark', icon: 'moon' },
  { mode: 'system', icon: 'monitor' },
];

/** Avatar menu: identity, profile, theme (light, dark, system), language, density, shortcuts and sign out. */
@Component({
  selector: 'app-user-menu',
  imports: [AppTooltip, Avatar, DropdownMenu, LanguageSwitch, ShellIcon],
  templateUrl: './user-menu.html',
  styleUrl: './user-menu.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class UserMenu {
  private readonly auth = inject(AuthStore);
  private readonly assign = inject(LOCATION_ASSIGN);
  private readonly loginUrl = inject(LOGIN_URL);
  private readonly theme = inject(ThemeService);
  private readonly preferences = inject(UiPreferencesService);
  private readonly avatars = inject(AvatarUrlService);

  private readonly avatarWatch = signal<AvatarUrlWatch | null>(null);

  /** Profile lives in the workspace application: opened with a full-page navigation. */
  readonly profileUrl = input('/workspace/profile');
  readonly openShortcuts = output<void>();

  protected readonly t = injectMessages(USER_MENU_MESSAGES);
  protected readonly user = this.auth.user;
  protected readonly photo = computed(() => this.avatarWatch()?.url() ?? null);
  protected readonly roleLabel = computed(() => {
    const current = this.user();
    return current ? this.t().roles[current.role] : '';
  });
  protected readonly themeChoices = THEME_CHOICES;
  protected readonly themeLabels = computed(() => this.t().themes);
  protected readonly themeMode = this.theme.mode;
  protected readonly compact = computed(() => this.preferences.density() === 'compact');

  constructor() {
    // One avatar reader per signed-in user; the previous reader is released when the user changes.
    effect((onCleanup) => {
      const current = this.user();
      const watch = current
        ? this.avatars.watch(current.id, current.avatarKey !== null, current.avatarKey ?? '')
        : null;
      this.avatarWatch.set(watch);
      onCleanup(() => watch?.release());
    });
  }

  protected goToProfile(): void {
    this.assign(this.profileUrl());
  }

  protected setTheme(mode: ThemeMode): void {
    this.theme.setMode(mode);
  }

  protected toggleDensity(): void {
    this.preferences.setDensity(this.compact() ? 'comfortable' : 'compact');
  }

  protected signOut(): void {
    this.auth.logout();
    this.assign(this.loginUrl);
  }
}
