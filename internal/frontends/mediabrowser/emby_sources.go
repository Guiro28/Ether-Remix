package mediabrowser

import (
	"strconv"
	"strings"
)

// embyNamedMediaSources gives every media source a Name. Emby Server always
// sends one, and Emby for Android TV lists the names in its version picker:
// a missing Name made the picker throw, so a movie or episode page stayed
// black and the app closed.
func embyNamedMediaSources(sources any, fallback string) {
	list, ok := sources.([]any)
	if !ok {
		return
	}
	for n, raw := range list {
		source, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if name, _ := source["Name"].(string); strings.TrimSpace(name) != "" {
			continue
		}
		switch label := embySourceLabel(source); {
		case label != "":
			source["Name"] = label
		case fallback != "" && len(list) == 1:
			source["Name"] = fallback
		default:
			source["Name"] = "Version " + strconv.Itoa(n+1)
		}
	}
}

// embySourceLabel is "1080p · HEVC" from the source's video stream.
func embySourceLabel(source map[string]any) string {
	streams, _ := source["MediaStreams"].([]any)
	for _, raw := range streams {
		stream, ok := raw.(map[string]any)
		if !ok || stream["Type"] != "Video" {
			continue
		}
		width, height := anyInt(stream["Width"]), anyInt(stream["Height"])
		parts := []string{}
		switch {
		case width >= 3200 || height >= 1800:
			parts = append(parts, "4K")
		case width >= 1800 || height >= 1000:
			parts = append(parts, "1080p")
		case width >= 1200 || height >= 700:
			parts = append(parts, "720p")
		case width > 0 || height > 0:
			parts = append(parts, "SD")
		}
		codec, _ := stream["Codec"].(string)
		if label := videoCodecLabel(codec); label != "" {
			parts = append(parts, label)
		}
		return strings.Join(parts, " · ")
	}
	return ""
}

func anyInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}
