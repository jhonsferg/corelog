import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  forwardRef,
  signal,
  viewChildren,
} from '@angular/core';
import { ControlValueAccessor, NG_VALUE_ACCESSOR } from '@angular/forms';
import { injectMessages } from '@corelog/core';

import { PROJECT_ICON_PICKER_MESSAGES } from './project-icon-picker.messages';

export interface ProjectIconOption {
  /** PrimeIcons class stored in the project; empty means "show the key initials". */
  readonly value: string;
  readonly label: string;
}

type IconName = keyof typeof PROJECT_ICON_PICKER_MESSAGES.es.names;

/** The icons in the order the picker shows them; the names are the keys of the texts. */
const ICON_CHOICES: readonly { readonly value: string; readonly name: IconName }[] = [
  { value: '', name: 'none' },
  { value: 'pi pi-briefcase', name: 'briefcase' },
  { value: 'pi pi-compass', name: 'compass' },
  { value: 'pi pi-star', name: 'star' },
  { value: 'pi pi-bolt', name: 'bolt' },
  { value: 'pi pi-heart', name: 'heart' },
  { value: 'pi pi-globe', name: 'globe' },
  { value: 'pi pi-shield', name: 'shield' },
  { value: 'pi pi-code', name: 'code' },
  { value: 'pi pi-chart-bar', name: 'chartBar' },
  { value: 'pi pi-cog', name: 'cog' },
  { value: 'pi pi-flag', name: 'flag' },
  { value: 'pi pi-bookmark', name: 'bookmark' },
  { value: 'pi pi-cloud', name: 'cloud' },
  { value: 'pi pi-database', name: 'database' },
  { value: 'pi pi-mobile', name: 'mobile' },
  { value: 'pi pi-shopping-cart', name: 'cart' },
];

/** Icon of a project as a keyboard-navigable radio group (arrows move and choose). */
@Component({
  selector: 'app-project-icon-picker',
  templateUrl: './project-icon-picker.html',
  styleUrl: './project-icon-picker.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  providers: [
    { provide: NG_VALUE_ACCESSOR, useExisting: forwardRef(() => ProjectIconPicker), multi: true },
  ],
})
export class ProjectIconPicker implements ControlValueAccessor {
  protected readonly t = injectMessages(PROJECT_ICON_PICKER_MESSAGES);
  protected readonly options = computed<ProjectIconOption[]>(() =>
    ICON_CHOICES.map((choice) => ({ value: choice.value, label: this.t().names[choice.name] })),
  );
  protected readonly value = signal('');
  protected readonly disabled = signal(false);

  private readonly buttons = viewChildren<ElementRef<HTMLButtonElement>>('option');
  private onChangeFn: (value: string) => void = () => {};
  private onTouchedFn: () => void = () => {};

  writeValue(value: string | null): void {
    this.value.set(value ?? '');
  }

  registerOnChange(fn: (value: string) => void): void {
    this.onChangeFn = fn;
  }

  registerOnTouched(fn: () => void): void {
    this.onTouchedFn = fn;
  }

  setDisabledState(isDisabled: boolean): void {
    this.disabled.set(isDisabled);
  }

  /** The tab stop is the chosen option; an unknown stored value falls back to the first one. */
  protected isTabStop(option: ProjectIconOption): boolean {
    const known = this.options().some((item) => item.value === this.value());
    return known ? option.value === this.value() : option.value === '';
  }

  protected choose(option: ProjectIconOption): void {
    if (this.disabled()) return;
    this.value.set(option.value);
    this.onChangeFn(option.value);
    this.onTouchedFn();
  }

  protected onKeydown(event: KeyboardEvent, index: number): void {
    const options = this.options();
    const last = options.length - 1;
    let next: number | null = null;
    switch (event.key) {
      case 'ArrowRight':
      case 'ArrowDown':
        next = index === last ? 0 : index + 1;
        break;
      case 'ArrowLeft':
      case 'ArrowUp':
        next = index === 0 ? last : index - 1;
        break;
      case 'Home':
        next = 0;
        break;
      case 'End':
        next = last;
        break;
    }
    if (next === null) return;
    event.preventDefault();
    this.choose(options[next]);
    this.buttons()[next]?.nativeElement.focus();
  }
}
