import { ChangeDetectionStrategy, Component } from '@angular/core';
import { LanguageFab } from '@corelog/ui/language-fab';
import { ThemeToggleFab } from '@corelog/ui/theme-toggle-fab';

/**
 * The floating buttons of the screens outside the app shell: the language button above the theme button, in one
 * group. Every screen that shows them gets the same position and size, so the two cannot drift apart.
 */
@Component({
  selector: 'app-floating-controls',
  imports: [LanguageFab, ThemeToggleFab],
  templateUrl: './floating-controls.html',
  styleUrl: './floating-controls.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class FloatingControls {}
