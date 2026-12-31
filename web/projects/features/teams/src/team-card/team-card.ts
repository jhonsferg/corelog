import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { Team, injectMessages } from '@corelog/core';

import { TEAM_COMMON_MESSAGES } from '../shared/team-common.messages';
import { memberCountText } from '../shared/team-messages';
import { TeamTile } from '../team-tile/team-tile';
import { TEAM_CARD_MESSAGES } from './team-card.messages';

/**
 * Card of a team in the list. The whole card is the link to the team page. It shows the member count only:
 * the API exposes no team lead, so no person is presented as the one in charge.
 */
@Component({
  selector: 'app-team-card',
  imports: [RouterLink, TeamTile],
  templateUrl: './team-card.html',
  styleUrl: './team-card.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class TeamCard {
  readonly team = input.required<Team>();

  protected readonly t = injectMessages(TEAM_CARD_MESSAGES);
  private readonly common = injectMessages(TEAM_COMMON_MESSAGES);

  protected readonly memberCount = computed(() =>
    memberCountText(this.team().memberCount, this.common()),
  );
}
