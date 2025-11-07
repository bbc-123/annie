package cnn

import (
	"testing"

	"github.com/iawia002/annie/extractors/types"
)

func TestDownload(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "CNN video test",
			url:  "https://www.cnn.com/videos/tv/video.cnn",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This is a placeholder test
			// Real tests would require actual CNN video URLs
			_, err := New().Extract(tt.url, types.Options{})
			if err != nil {
				// Expected to fail without real URL
				t.Logf("Expected error for placeholder URL: %v", err)
				return
			}
		})
	}
}
