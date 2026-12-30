import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { ThemeMode, ThemeService, UiDensity, UiPreferencesService } from '@corelog/core';
import { Section } from '@corelog/ui/section';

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

const THEME_OPTIONS: readonly ThemeOption[] = [
  { value: 'light', label: 'Light', hint: 'Light background, the most usual' },
  { value: 'dark', label: 'Dark', hint: 'Dark background, more comfortable in low light' },
  { value: 'system', label: 'System', hint: 'Follows the theme of your device' },
];

const DENSITY_OPTIONS: readonly DensityOption[] = [
  { value: 'comfortable', label: 'Comfortable', hint: 'Rows with more space between them' },
  { value: 'compact', label: 'Compact', hint: 'More rows visible in tables' },
];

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
  protected readonly themeOptions = THEME_OPTIONS;
  protected readonly densityOptions = DENSITY_OPTIONS;
}
