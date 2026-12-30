import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  input,
  model,
  viewChildren,
} from '@angular/core';
import { CATALOG_COLORS, CATALOG_ICONS } from '@corelog/core';
import { CatalogIcon } from '@corelog/ui/catalog-icon';

export type PaletteKind = 'icon' | 'color';

const COLOR_NAMES: Readonly<Record<string, string>> = {
  gray: 'Gray',
  red: 'Red',
  orange: 'Orange',
  amber: 'Amber',
  green: 'Green',
  teal: 'Teal',
  blue: 'Blue',
  indigo: 'Indigo',
  purple: 'Purple',
  pink: 'Pink',
};

const ICON_NAMES: Readonly<Record<string, string>> = {
  task: 'Task',
  bug: 'Error',
  story: 'Story',
  epic: 'Epic',
  subtask: 'Subtask',
  star: 'Star',
  flag: 'Flag',
  bolt: 'Bolt',
  alert: 'Alert',
  check: 'Check mark',
  layers: 'Layers',
  tag: 'Label',
  book: 'Book',
  rocket: 'Rocket',
  shield: 'Shield',
  clock: 'Clock',
  circle: 'Circle',
  'arrow-up': 'Up arrow',
  'arrow-down': 'Down arrow',
  minus: 'Guion',
  'chevrons-up': 'Double up arrow',
  'chevrons-down': 'Double down arrow',
};

interface PaletteOption {
  readonly key: string;
  readonly name: string;
}

/**
 * Single choice over the icon or the color palette of the catalogs, as a radio group: one stop in the Tab
 * order, arrow keys move the choice. Icons are drawn in the chosen `tint`.
 */
@Component({
  selector: 'app-palette-picker',
  imports: [CatalogIcon],
  templateUrl: './palette-picker.html',
  styleUrl: './palette-picker.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PalettePicker {
  readonly kind = input.required<PaletteKind>();
  /** Accessible name of the group ("Icon", "Color"). */
  readonly label = input.required<string>();
  /** Color key used to draw the icons of an icon picker. */
  readonly tint = input<string | null>(null);
  readonly value = model<string | null>(null);

  private readonly buttons = viewChildren<ElementRef<HTMLButtonElement>>('option');

  protected readonly options = computed<readonly PaletteOption[]>(() =>
    this.kind() === 'icon'
      ? CATALOG_ICONS.map((key) => ({ key, name: ICON_NAMES[key] ?? key }))
      : CATALOG_COLORS.map((key) => ({ key, name: COLOR_NAMES[key] ?? key })),
  );
  /** The option that takes the Tab stop: the selected one, else the first. */
  protected readonly stop = computed(() => {
    const index = this.options().findIndex((option) => option.key === this.value());
    return index < 0 ? 0 : index;
  });

  protected choose(key: string): void {
    this.value.set(key);
  }

  protected onKeydown(event: KeyboardEvent, index: number): void {
    const count = this.options().length;
    let next: number;
    switch (event.key) {
      case 'ArrowRight':
      case 'ArrowDown':
        next = (index + 1) % count;
        break;
      case 'ArrowLeft':
      case 'ArrowUp':
        next = (index - 1 + count) % count;
        break;
      case 'Home':
        next = 0;
        break;
      case 'End':
        next = count - 1;
        break;
      default:
        return;
    }
    event.preventDefault();
    this.value.set(this.options()[next].key);
    this.buttons()[next]?.nativeElement.focus();
  }
}
