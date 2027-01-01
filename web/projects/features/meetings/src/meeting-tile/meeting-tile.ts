import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  effect,
  input,
  viewChild,
} from '@angular/core';
import { injectMessages } from '@corelog/core';

import type { MeetingTile } from '../meeting-call';
import { MEETING_TILE_MESSAGES } from './meeting-tile.messages';

/**
 * One square of the video grid: the camera or the shared screen of a participant. The LiveKit
 * tracks are attached to the elements of this component and detached when the track changes or
 * the tile is destroyed, so no media element keeps a track of a participant who has left.
 *
 * The call rebuilds every tile object on each participant event (speaker changes included). The
 * attach effects read the track through a computed, so they run only when LiveKit swaps the track:
 * attaching again on every rebuild would restart the video and show a black frame each time.
 */
@Component({
  selector: 'app-meeting-tile',
  templateUrl: './meeting-tile.html',
  styleUrl: './meeting-tile.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    class: 'meeting-tile-host',
    '[class.meeting-tile-host--screen]': "tile().kind === 'screen'",
  },
})
export class MeetingTileView {
  readonly tile = input.required<MeetingTile>();

  private readonly videoElement = viewChild<ElementRef<HTMLVideoElement>>('video');
  private readonly audioElement = viewChild<ElementRef<HTMLAudioElement>>('audio');
  private readonly videoTrack = computed(() => this.tile().video);
  private readonly audioTrack = computed(() => this.tile().audio);

  protected readonly t = injectMessages(MEETING_TILE_MESSAGES);
  protected readonly label = computed(() => {
    const { name, kind, isLocal } = this.tile();
    if (kind === 'screen') return this.t().screen(name);
    return isLocal ? this.t().you(name) : name;
  });
  protected readonly initial = computed(
    () => this.tile().name.trim().charAt(0).toUpperCase() || '?',
  );

  constructor() {
    effect((onCleanup) => {
      const element = this.videoElement()?.nativeElement;
      const track = this.videoTrack();
      if (!element || !track) return;
      track.attach(element);
      onCleanup(() => track.detach(element));
    });
    effect((onCleanup) => {
      const element = this.audioElement()?.nativeElement;
      const track = this.audioTrack();
      if (!element || !track) return;
      track.attach(element);
      onCleanup(() => track.detach(element));
    });
  }
}
