import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import {
  injectMessages,
  ThemeMode,
  ThemeService,
  UiDensity,
  UiPreferencesService,
} from '@corelog/core';
import { Section } from '@corelog/ui/section';

import { APPEARANCE_SECTION_MESSAGES } from './appearance-section.messages';

interface ThemeOption {
  readonly value: ThemeMode;
  readonly label: string;
  readonly hint: string;
}

interface DensityOption {
  readonly value: UiDensity;
  readonly label: string;
  readonly hint: string;
}

const THEME_VALUES: readonly ThemeMode[] = ['light', 'dark', 'system'];
const DENSITY_VALUES: readonly UiDensity[] = ['comfortable', 'compact'];

/** Theme (light, dark or follow the system) and table density. Both are saved in this browser. */
@Component({
  selector: 'app-profile-appearance-section',
  imports: [Section],
  templateUrl: './appearance-section.html',
  styleUrl: './appearance-section.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProfileAppearanceSection {
  protected readonly theme = inject(ThemeService);
  protected readonly preferences = inject(UiPreferencesService);
  protected readonly t = injectMessages(APPEARANCE_SECTION_MESSAGES);
  protected readonly themeOptions = computed<readonly ThemeOption[]>(() =>
    THEME_VALUES.map((value) => ({ value, ...this.t().themes[value] })),
  );
  protected readonly densityOptions = computed<readonly DensityOption[]>(() =>
    DENSITY_VALUES.map((value) => ({ value, ...this.t().densities[value] })),
  );
}
