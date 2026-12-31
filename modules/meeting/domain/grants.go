package domain

// TrackSource names the kind of track a participant publishes. The media adapter maps it to the SDK's source.
type TrackSource string

const (
	SourceCamera           TrackSource = "camera"
	SourceMicrophone       TrackSource = "microphone"
	SourceScreenShare      TrackSource = "screen_share"
	SourceScreenShareAudio TrackSource = "screen_share_audio"
)

// Valid reports whether s is a known track source.
func (s TrackSource) Valid() bool {
	switch s {
	case SourceCamera, SourceMicrophone, SourceScreenShare, SourceScreenShareAudio:
		return true
	}
	return false
}

// MediaGrant is the media permission set of a token. It is derived from the role only.
type MediaGrant struct {
	CanPublish     bool
	CanSubscribe   bool
	CanPublishData bool
	// Sources lists the track sources the participant may publish. Empty means none.
	Sources []TrackSource
}

// GrantsFor returns the media grant of a role.
//
// host, cohost and member publish every source and use the data channel. guest publishes camera and microphone only,
// with no data channel, so a link visitor cannot share the screen or send data messages.
func GrantsFor(role Role) MediaGrant {
	switch role {
	case RoleHost, RoleCohost, RoleMember:
		return MediaGrant{
			CanPublish:     true,
			CanSubscribe:   true,
			CanPublishData: true,
			Sources:        []TrackSource{SourceCamera, SourceMicrophone, SourceScreenShare, SourceScreenShareAudio},
		}
	case RoleGuest:
		return MediaGrant{
			CanPublish:   true,
			CanSubscribe: true,
			Sources:      []TrackSource{SourceCamera, SourceMicrophone},
		}
	}
	return MediaGrant{}
}
