import {
  useTracks, GridLayout, FocusLayout, FocusLayoutContainer, CarouselLayout, ParticipantTile,
} from "@livekit/components-react";
import { Track } from "livekit-client";
import { effectiveViewMode, type ViewMode } from "./viewMode";

export function Stage({ view }: { view: ViewMode }) {
  const tracks = useTracks(
    [
      { source: Track.Source.Camera, withPlaceholder: true },
      { source: Track.Source.ScreenShare, withPlaceholder: false },
    ],
    { onlySubscribed: false },
  );
  const screenTracks = tracks.filter((t) => t.source === Track.Source.ScreenShare);
  const cameraTracks = tracks.filter((t) => t.source === Track.Source.Camera);
  const mode = effectiveViewMode(view, screenTracks.length > 0);

  if (mode === "speaker") {
    const focus = screenTracks[0] ?? cameraTracks[0];
    const rest = tracks.filter((t) => t !== focus);
    return (
      <div className="stage stage-speaker">
        <FocusLayoutContainer>
          {focus && <FocusLayout trackRef={focus} />}
          <CarouselLayout tracks={rest}>
            <ParticipantTile />
          </CarouselLayout>
        </FocusLayoutContainer>
      </div>
    );
  }
  return (
    <div className="stage stage-gallery">
      <GridLayout tracks={cameraTracks}>
        <ParticipantTile />
      </GridLayout>
    </div>
  );
}
