package application

import (
	"encoding/json"
	"testing"

	"github.com/vishen/go-chromecast/cast"
)

func TestMediaFinished(t *testing.T) {
	tests := []struct {
		name     string
		payload  string
		finished bool
	}{
		{
			name:     "playing",
			payload:  `{"type":"MEDIA_STATUS","status":[{"mediaSessionId":20,"playerState":"PLAYING","media":{"contentId":"http://192.168.1.50:48291?media_file=a.mkv"}}]}`,
			finished: false,
		},
		{
			name:     "finished",
			payload:  `{"type":"MEDIA_STATUS","status":[{"mediaSessionId":20,"playerState":"IDLE","idleReason":"FINISHED"}]}`,
			finished: true,
		},
		{
			name:     "finished, next item in the playlist loading",
			payload:  `{"type":"MEDIA_STATUS","status":[{"mediaSessionId":20,"playerState":"IDLE","idleReason":"FINISHED","loadingItemId":2}]}`,
			finished: false,
		},
		{
			name:     "interrupted by next at the end of a playlist",
			payload:  `{"type":"MEDIA_STATUS","status":[{"mediaSessionId":20,"playerState":"IDLE","idleReason":"INTERRUPTED","currentItemId":3}]}`,
			finished: true,
		},
		{
			// What a Chromecast sends when a media is loaded while another one
			// is playing (seen on a Chromecast 2nd gen, December 2026).
			name:     "interrupted by loading a new media",
			payload:  `{"type":"MEDIA_STATUS","status":[{"mediaSessionId":20,"playbackRate":1,"playerState":"IDLE","currentTime":0,"currentItemId":1,"idleReason":"INTERRUPTED","extendedStatus":{"playerState":"LOADING","media":{"contentId":"http://192.168.1.50:48291?media_file=b.mkv&live_streaming=false","contentType":"","streamType":"BUFFERED","duration":0},"mediaSessionId":21}}],"requestId":0}`,
			finished: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := cast.MediaStatusResponse{}
			if err := json.Unmarshal([]byte(tt.payload), &resp); err != nil {
				t.Fatal(err)
			}
			if len(resp.Status) != 1 {
				t.Fatalf("got %d statuses, want 1", len(resp.Status))
			}
			if got := mediaFinished(resp.Status[0]); got != tt.finished {
				t.Errorf("mediaFinished() = %v, want %v", got, tt.finished)
			}
		})
	}
}
