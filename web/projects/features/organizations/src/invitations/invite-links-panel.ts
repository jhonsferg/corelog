import { ChangeDetectionStrategy, Component, input, output, inject } from '@angular/core';
import { Button } from 'primeng/button';
import {
  InvitationCreated,
  NotificationService,
  ROLE_LABEL_MESSAGES,
  OrgRole,
  injectMessages,
} from '@corelog/core';
import { Lozenge } from '@corelog/ui/lozenge';
import { Section, SectionActions } from '@corelog/ui/section';
import { AppTooltip } from '@corelog/ui/tooltip';

import { copyText } from '../shared/copy-text';
import { INVITE_LINKS_PANEL_MESSAGES } from './invite-links-panel.messages';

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

  protected readonly t = injectMessages(INVITE_LINKS_PANEL_MESSAGES);
  private readonly roleLabels = injectMessages(ROLE_LABEL_MESSAGES);

  protected roleLabel(role: OrgRole): string {
    return this.roleLabels()[role];
  }

  protected async copy(url: string): Promise<void> {
    if (await copyText(url)) {
      this.notify.success(this.t().copied);
    } else {
      this.notify.error(this.t().copyFailed);
    }
  }
}
