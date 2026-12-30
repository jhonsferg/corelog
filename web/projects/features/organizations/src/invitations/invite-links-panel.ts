import { ChangeDetectionStrategy, Component, input, output, inject } from '@angular/core';
import { Button } from 'primeng/button';
import { InvitationCreated, NotificationService, ROLE_LABELS, OrgRole } from '@corelog/core';
import { Lozenge } from '@corelog/ui/lozenge';
import { Section, SectionActions } from '@corelog/ui/section';
import { AppTooltip } from '@corelog/ui/tooltip';

import { copyText } from '../shared/copy-text';

/**
 * Accept links of the invitations just created or resent. The plain token is only returned once by the
 * API, so this panel explains that the link cannot be shown again.
 */
@Component({
  selector: 'app-invite-links-panel',
  imports: [AppTooltip, Button, Lozenge, Section, SectionActions],
  templateUrl: './invite-links-panel.html',
  styleUrl: './invite-links-panel.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InviteLinksPanel {
  private readonly notify = inject(NotificationService);

  readonly invitations = input.required<InvitationCreated[]>();
  readonly dismissed = output<void>();

  protected roleLabel(role: OrgRole): string {
    return ROLE_LABELS[role];
  }

  protected async copy(url: string): Promise<void> {
    if (await copyText(url)) {
      this.notify.success('Link copied');
    } else {
      this.notify.error('Could not copy. Select the link and copy it manually.');
    }
  }
}
