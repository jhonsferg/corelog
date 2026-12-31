import { TestBed } from '@angular/core/testing';
import type { Track } from 'livekit-client';

import type { MeetingTile } from '../meeting-call';
import { MeetingTileView } from './meeting-tile';

function fakeTrack(): Track {
  return { attach: vi.fn(), detach: vi.fn() } as unknown as Track;
}

function tile(overrides: Partial<MeetingTile> = {}): MeetingTile {
  return {
    id: 'p1:camera',
    identity: 'p1',
    name: 'Ana',
    isLocal: false,
    kind: 'camera',
    video: null,
    audio: null,
    cameraOn: false,
    micOn: true,
    speaking: false,
    ...overrides,
  };
}

function setup(value: MeetingTile) {
  TestBed.configureTestingModule({ imports: [MeetingTileView] });
  const fixture = TestBed.createComponent(MeetingTileView);
  fixture.componentRef.setInput('tile', value);
  fixture.detectChanges();
  return fixture;
}

describe('MeetingTileView', () => {
  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('shows the initial of a participant whose camera is off', () => {
    const fixture = setup(tile({ name: 'ana' }));
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';

    expect(text).toContain('A');
    expect(fixture.nativeElement.querySelector('video')).toBeNull();
  });

  it('attaches the video track once and keeps it when the tile is rebuilt', () => {
    const track = fakeTrack();
    const fixture = setup(tile({ video: track }));
    expect(track.attach).toHaveBeenCalledTimes(1);

    // The call rebuilds the tile object on every speaker change; the track is the same instance.
    fixture.componentRef.setInput('tile', tile({ video: track, speaking: true }));
    fixture.detectChanges();

    expect(track.attach).toHaveBeenCalledTimes(1);
    expect(track.detach).not.toHaveBeenCalled();
  });

  it('detaches the old track and attaches the new one when the track changes', () => {
    const first = fakeTrack();
    const second = fakeTrack();
    const fixture = setup(tile({ video: first }));

    fixture.componentRef.setInput('tile', tile({ video: second }));
    fixture.detectChanges();

    expect(first.detach).toHaveBeenCalledTimes(1);
    expect(second.attach).toHaveBeenCalledTimes(1);
  });

  it('detaches the track when the camera goes off', () => {
    const track = fakeTrack();
    const fixture = setup(tile({ video: track }));

    fixture.componentRef.setInput('tile', tile({ video: null }));
    fixture.detectChanges();

    expect(track.detach).toHaveBeenCalledTimes(1);
    expect(fixture.nativeElement.querySelector('video')).toBeNull();
  });

  it('detaches the track when the tile is destroyed', () => {
    const track = fakeTrack();
    const fixture = setup(tile({ video: track }));

    fixture.destroy();

    expect(track.detach).toHaveBeenCalledTimes(1);
  });
});
