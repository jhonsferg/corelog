import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { BacklogIssue, injectMessages, issuePath } from '@corelog/core';
import { CatalogIcon } from '@corelog/ui/catalog-icon';
import { Lozenge, LozengeCategory } from '@corelog/ui/lozenge';
import { UserAvatar } from '@corelog/ui/user-avatar';

import { BACKLOG_ISSUE_PANEL_MESSAGES } from './backlog-issue-panel.messages';
import { hoursLabel } from '../shared/planning-format';
import { PLANNING_FORMAT_MESSAGES } from '../shared/planning-format.messages';

const CATEGORY: Readonly<Record<string, LozengeCategory>> = {
  todo: 'todo',
  in_progress: 'progress',
  done: 'done',
};

/** Compact view of the selected backlog issue, with a link to the full issue. */
@Component({
  selector: 'app-backlog-issue-panel',
  imports: [CatalogIcon, Lozenge, RouterLink, UserAvatar],
  templateUrl: './backlog-issue-panel.html',
  styleUrl: './backlog-issue-panel.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BacklogIssuePanel {
  readonly issue = input.required<BacklogIssue>();
  readonly closed = output<void>();

  protected readonly t = injectMessages(BACKLOG_ISSUE_PANEL_MESSAGES);
  private readonly planningFormat = injectMessages(PLANNING_FORMAT_MESSAGES);

  protected readonly href = computed(() => issuePath(this.issue().key));
  protected readonly category = computed(() => CATEGORY[this.issue().statusCategory] ?? 'todo');
  protected readonly estimate = computed(() =>
    hoursLabel(this.issue().originalEstimateSeconds ?? 0, this.planningFormat()),
  );
}
