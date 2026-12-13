package mediabrowser

import "testing"

func TestEmbyNamedMediaSources(t *testing.T) {
	sources := []any{
		map[string]any{"Id": "a", "MediaStreams": []any{map[string]any{"Type": "Video", "Width": 3840, "Height": 1600, "Codec": "hevc"}}},
		map[string]any{"Id": "b", "Name": "Director's Cut"},
		map[string]any{"Id": "c", "MediaStreams": []any{map[string]any{"Type": "Audio", "Codec": "aac"}}},
		map[string]any{"Id": "d", "Name": nil, "MediaStreams": []any{map[string]any{"Type": "Video", "Width": float64(1280), "Height": float64(720), "Codec": "h264"}}},
	}
	embyNamedMediaSources(sources, "Heart of the Beast")
	want := []string{"4K · HEVC", "Director's Cut", "Version 3", "720p · H.264"}
	for n, raw := range sources {
		if got := raw.(map[string]any)["Name"]; got != want[n] {
			t.Errorf("source %d name = %v, want %q", n, got, want[n])
		}
	}
	single := []any{map[string]any{"Id": "a"}}
	embyNamedMediaSources(single, "Heart of the Beast")
	if got := single[0].(map[string]any)["Name"]; got != "Heart of the Beast" {
		t.Errorf("single source name = %v", got)
	}
}
