import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  effect,
  input,
  viewChild,
} from '@angular/core';
import type { MeetingTile } from '../meeting-call';

/**
 * One square of the video grid: the camera or the shared screen of a participant. The LiveKit
 * tracks are attached to the elements of this component and detached when the track changes or
 * the tile is destroyed, so no media element keeps a track of a participant who has left.
 */
@Component({
  selector: 'app-meeting-tile',
  templateUrl: './meeting-tile.html',
  styleUrl: './meeting-tile.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MeetingTileView {
  readonly tile = input.required<MeetingTile>();

  private readonly videoElement = viewChild<ElementRef<HTMLVideoElement>>('video');
  private readonly audioElement = viewChild<ElementRef<HTMLAudioElement>>('audio');

  protected readonly label = computed(() => {
    const { name, kind, isLocal } = this.tile();
    if (kind === 'screen') return `Pantalla de ${name}`;
    return isLocal ? `${name} (tú)` : name;
  });
  protected readonly initial = computed(
    () => this.tile().name.trim().charAt(0).toUpperCase() || '?',
  );

  constructor() {
    effect((onCleanup) => {
      const element = this.videoElement()?.nativeElement;
      const track = this.tile().video;
      if (!element || !track) return;
      track.attach(element);
      onCleanup(() => track.detach(element));
    });
    effect((onCleanup) => {
      const element = this.audioElement()?.nativeElement;
      const track = this.tile().audio;
      if (!element || !track) return;
      track.attach(element);
      onCleanup(() => track.detach(element));
    });
  }
}
