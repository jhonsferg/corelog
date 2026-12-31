import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import type { MeetingLobbyRequest, MeetingParticipant, MeetingTrackSource } from '@corelog/core';
import { Button } from 'primeng/button';

import { formatMeetingDate, MEETING_ROLE_LABELS, MEETING_TRACK_LABELS } from '../meeting-format';

/** Tracks a moderator can mute from the panel, in the order of the buttons. */
const MUTABLE_SOURCES: readonly MeetingTrackSource[] = ['microphone', 'camera'];

/**
 * Moderation of the open session for hosts and co-hosts: the participants with their mute and remove
 * actions, the lock of the room and, for the host, the end of the meeting. It only shows and emits;
 * the room store makes the calls.
 */
@Component({
  selector: 'app-meeting-host-panel',
  imports: [Button],
  templateUrl: './meeting-host-panel.html',
  styleUrl: './meeting-host-panel.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MeetingHostPanel {
  readonly participants = input<readonly MeetingParticipant[]>([]);
  readonly locked = input(false);
  readonly isHost = input(false);
  readonly busy = input(false);
  /** Identity of the signed-in member, so the panel does not offer actions on that person. */
  readonly selfId = input<string | null>(null);
  readonly actionError = input<string | null>(null);
  /** Requests waiting in the lobby, oldest first. */
  readonly waiting = input<readonly MeetingLobbyRequest[]>([]);

  readonly mute = output<{ participant: MeetingParticipant; source: MeetingTrackSource }>();
  readonly remove = output<MeetingParticipant>();
  readonly lockChange = output<boolean>();
  readonly endRequested = output<void>();
  readonly admit = output<MeetingLobbyRequest>();
  readonly deny = output<MeetingLobbyRequest>();

  protected readonly roleLabels = MEETING_ROLE_LABELS;
  protected readonly formatDate = formatMeetingDate;
  protected readonly trackLabels = MEETING_TRACK_LABELS;
  protected readonly mutable = MUTABLE_SOURCES;
  protected readonly others = computed(() =>
    this.participants().filter((participant) => participant.id !== this.selfId()),
  );
}
