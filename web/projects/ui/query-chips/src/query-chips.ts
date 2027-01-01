import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { injectMessages } from '@corelog/core';

import { QUERY_CHIPS_MESSAGES } from './query-chips.messages';
import type { QueryChip } from '@corelog/core';

/** Removable chips of the active basic filters of the issue navigator. */
@Component({
  selector: 'app-query-chips',
  templateUrl: './query-chips.html',
  styleUrl: './query-chips.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class QueryChips {
  protected readonly t = injectMessages(QUERY_CHIPS_MESSAGES);

  readonly chips = input<readonly QueryChip[]>([]);
  readonly remove = output<QueryChip>();
  readonly clear = output<void>();
}
