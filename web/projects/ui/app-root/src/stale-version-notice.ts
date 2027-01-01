import { ChangeDetectionStrategy, Component, inject } from '@angular/core';

import { ChunkRecovery, injectMessages } from '@corelog/core';

import { STALE_VERSION_NOTICE_MESSAGES } from './stale-version-notice.messages';

/** Notice shown when a lazy screen cannot load because a new version was published. */
@Component({
  selector: 'app-stale-version-notice',
  templateUrl: './stale-version-notice.html',
  styleUrl: './stale-version-notice.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class StaleVersionNotice {
  protected readonly t = injectMessages(STALE_VERSION_NOTICE_MESSAGES);
  protected readonly recovery = inject(ChunkRecovery);
}
