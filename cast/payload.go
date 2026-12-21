package cast

var (
	// Known Payload headers
	ConnectHeader      = PayloadHeader{Type: "CONNECT"}
	CloseHeader        = PayloadHeader{Type: "CLOSE"}
	GetStatusHeader    = PayloadHeader{Type: "GET_STATUS"}
	PongHeader         = PayloadHeader{Type: "PONG"}              // Response to PING payload
	LaunchHeader       = PayloadHeader{Type: "LAUNCH"}            // Launches a new chromecast app
	StopHeader         = PayloadHeader{Type: "STOP"}              // Stop playing current media
	PlayHeader         = PayloadHeader{Type: "PLAY"}              // Plays / unpauses the running app
	PauseHeader        = PayloadHeader{Type: "PAUSE"}             // Pauses the running app
	SeekHeader         = PayloadHeader{Type: "SEEK"}              // Seek into the running app
	VolumeHeader       = PayloadHeader{Type: "SET_VOLUME"}        // Sets the volume
	LoadHeader         = PayloadHeader{Type: "LOAD"}              // Loads an application onto the chromecast
	QueueLoadHeader    = PayloadHeader{Type: "QUEUE_LOAD"}        // Loads an application onto the chromecast
	QueueUpdateHeader  = PayloadHeader{Type: "QUEUE_UPDATE"}      // Loads an application onto the chromecast
	SkipHeader         = PayloadHeader{Type: "SKIP_AD"}           // Skip add based off https://developers.google.com/cast/docs/reference/web_receiver/cast.framework.messages#.SKIP_AD
	PlaybackRateHeader = PayloadHeader{Type: "SET_PLAYBACK_RATE"} // Sets the playback rate of the playing media
)

type Payload interface {
	SetRequestId(id int)
}

type PayloadHeader struct {
	Type      string `json:"type"`
	RequestId int    `json:"requestId,omitempty"`
}

func (p *PayloadHeader) SetRequestId(id int) {
	p.RequestId = id
}

type QueueUpdate struct {
	PayloadHeader
	MediaSessionId int `json:"mediaSessionId,omitempty"`
	Jump           int `json:"jump,omitempty"`
}

type QueueLoad struct {
	PayloadHeader
	MediaSessionId int             `json:"mediaSessionId,omitempty"`
	CurrentTime    float32         `json:"currentTime"`
	StartIndex     int             `json:"startIndex"`
	RepeatMode     string          `json:"repeatMode"`
	Items          []QueueLoadItem `json:"items"`
}

type QueueLoadItem struct {
	Media            MediaItem `json:"media"`
	Autoplay         bool      `json:"autoplay"`
	PlaybackDuration int       `json:"playbackDuration"`
}

type MediaHeader struct {
	PayloadHeader
	MediaSessionId int     `json:"mediaSessionId"`
	CurrentTime    float32 `json:"currentTime"`
	RelativeTime   float32 `json:"relativeTime,omitempty"`
	ResumeState    string  `json:"resumeState"`
}

type SetPlaybackRate struct {
	PayloadHeader
	MediaSessionId int     `json:"mediaSessionId"`
	PlaybackRate   float32 `json:"playbackRate"`
}

type Volume struct {
	Level float32 `json:"level,omitempty"`
	Muted bool    `json:"muted"`
}

type ReceiverStatusResponse struct {
	PayloadHeader
	Status struct {
		Applications []Application `json:"applications"`
		Volume       Volume        `json:"volume"`
	} `json:"status"`
}

type Application struct {
	AppId        string `json:"appId"`
	DisplayName  string `json:"displayName"`
	IsIdleScreen bool   `json:"isIdleScreen"`
	SessionId    string `json:"sessionId"`
	StatusText   string `json:"statusText"`
	TransportId  string `json:"transportId"`
}

type ReceiverStatusRequest struct {
	PayloadHeader
	Applications []Application `json:"applications"`

	Volume Volume `json:"volume"`
}

type LaunchRequest struct {
	PayloadHeader
	AppId string `json:"appId"`
}

type LoadMediaCommand struct {
	PayloadHeader
	Media       MediaItem   `json:"media"`
	CurrentTime int         `json:"currentTime"`
	Autoplay    bool        `json:"autoplay"`
	QueueData   QueueData   `json:"queueData"`
	CustomData  interface{} `json:"customData"`
	// ActiveTrackIds are the ids of the tracks of the media to enable.
	ActiveTrackIds []int `json:"activeTrackIds,omitempty"`
}

type QueueData struct {
	StartIndex int `json:"startIndex"`
}

type MediaItem struct {
	ContentId   string        `json:"contentId"`
	ContentType string        `json:"contentType"`
	StreamType  string        `json:"streamType"`
	Duration    float32       `json:"duration"`
	Metadata    MediaMetadata `json:"metadata"`
	// Tracks are the extra tracks of the media, ie: subtitles.
	Tracks         []MediaTrack    `json:"tracks,omitempty"`
	TextTrackStyle *TextTrackStyle `json:"textTrackStyle,omitempty"`
}

// MediaTrack is a track of a media item.
// https://developers.google.com/cast/docs/reference/web_receiver/cast.framework.messages.Track
type MediaTrack struct {
	TrackId          int    `json:"trackId"`
	Type             string `json:"type"`
	Subtype          string `json:"subtype,omitempty"`
	Name             string `json:"name,omitempty"`
	Language         string `json:"language,omitempty"`
	TrackContentId   string `json:"trackContentId,omitempty"`
	TrackContentType string `json:"trackContentType,omitempty"`
}

// TextTrackStyle is how the text tracks are shown. Colours are "#RRGGBBAA".
// https://developers.google.com/cast/docs/reference/web_receiver/cast.framework.messages.TextTrackStyle
type TextTrackStyle struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	ForegroundColor string `json:"foregroundColor,omitempty"`
	EdgeType        string `json:"edgeType,omitempty"`
	EdgeColor       string `json:"edgeColor,omitempty"`
}

type MediaMetadata struct {
	MetadataType int     `json:"metadataType"`
	Artist       string  `json:"artist"`
	Title        string  `json:"title"`
	Subtitle     string  `json:"subtitle"`
	Images       []Image `json:"images"`
	ReleaseDate  string  `json:"releaseDate"`
}

type Image struct {
	URL    string `json:"url"`
	Height int    `json:"height"`
	Width  int    `json:"width"`
}

type Media struct {
	MediaSessionId int        `json:"mediaSessionId"`
	PlayerState    string     `json:"playerState"`
	PlaybackRate   float32    `json:"playbackRate"`
	CurrentTime    float32    `json:"currentTime"`
	IdleReason     string     `json:"idleReason"`
	Volume         Volume     `json:"volume"`
	CurrentItemId  int        `json:"currentItemId"`
	LoadingItemId  int        `json:"loadingItemId"`
	CustomData     CustomData `json:"customData"`

	Media MediaItem `json:"media"`

	// ExtendedStatus is set while a new media is being loaded: it has its
	// state (LOADING) and the media.
	ExtendedStatus ExtendedStatus `json:"extendedStatus"`
}

type ExtendedStatus struct {
	PlayerState    string    `json:"playerState"`
	MediaSessionId int       `json:"mediaSessionId"`
	Media          MediaItem `json:"media"`
}

type CustomData struct {
	PlayerState int `json:"playerState"`
}

type MediaStatusResponse struct {
	PayloadHeader
	Status []Media `json:"status"`
}

type SetVolume struct {
	PayloadHeader
	Volume Volume `json:"volume"`
}

type DeviceInfo struct {
	Name       string  `json:"name"`
	IpAddress  string  `json:"ip_address"`
	Locale     string  `json:"locale"`
	MacAddress string  `json:"mac_address"`
	Ssid       string  `json:"ssid"`
	Timezone   string  `json:"timezone"`
	UptimeSec  float64 `json:"uptime"`
	SsdpUdn    string  `json:"ssdp_udn"`
}
