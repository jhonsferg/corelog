import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  input,
  model,
  viewChildren,
} from '@angular/core';
import { injectMessages, NOTE_COLORS, type NoteColor } from '@corelog/core';
import { AppTooltip } from '@corelog/ui/tooltip';

import { NOTE_COLOR_PALETTE_MESSAGES } from './note-color-palette.messages';

/** Palette of the eight note colors, a keyboard-navigable radio group. */
@Component({
  selector: 'app-note-color-palette',
  imports: [AppTooltip],
  templateUrl: './note-color-palette.html',
  styleUrl: './note-color-palette.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NoteColorPalette {
  readonly value = model<NoteColor>('yellow');
  /** Accessible name of the group; the default is the palette name in the current language. */
  readonly label = input<string | null>(null);

  protected readonly t = injectMessages(NOTE_COLOR_PALETTE_MESSAGES);
  protected readonly colors = NOTE_COLORS;
  protected readonly groupLabel = computed(() => this.label() ?? this.t().label);
  private readonly swatches = viewChildren<ElementRef<HTMLButtonElement>>('swatch');

  protected select(color: NoteColor): void {
    this.value.set(color);
  }

  protected onKeydown(event: KeyboardEvent, index: number): void {
    const last = this.colors.length - 1;
    let next: number | null = null;
    if (event.key === 'ArrowRight' || event.key === 'ArrowDown')
      next = index === last ? 0 : index + 1;
    else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp')
      next = index === 0 ? last : index - 1;
    else if (event.key === 'Home') next = 0;
    else if (event.key === 'End') next = last;
    if (next === null) return;
    event.preventDefault();
    this.value.set(this.colors[next]);
    this.swatches()[next]?.nativeElement.focus();
  }
}
