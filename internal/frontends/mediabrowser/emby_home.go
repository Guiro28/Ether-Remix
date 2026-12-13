package mediabrowser

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/kit/ids"
)

// Emby for Android TV (2.x) builds its home screen from
// GET /Users/{userId}/HomeSections, and it reads that answer differently
// from the generic Emby shape homeSections writes:
//
//   - the body is a bare JSON array of HomeSection, not a query result;
//   - SectionType is compared in lower case ("latestmedia",
//     "smalllibrarytiles", "resume", "nextup"); other spellings are ignored;
//   - each row is titled with HomeSection.Name;
//   - a latestmedia or resume row is filled from
//     GET /Users/{userId}/Sections/{sectionId}/Items.
//
// Emby for Android TV gets that layout here: the Designer's Continue
// Watching, Up Next and ranked Top 10 rows, then one row per library, then
// the library tiles. Its library list leaves out the Designer rows, which it
// already shows on the home screen. Every other Emby client, and every
// Jellyfin client, keeps the generic answers.

// embyNativeHomeClient reports whether the request comes from Emby for
// Android TV, which names itself "AndroidTv" (2.1.x). Emby Web and Emby
// Theater read the generic answers.
func embyNativeHomeClient(dev frontend.Device) bool {
	client := strings.ToLower(strings.ReplaceAll(dev.Client, " ", ""))
	return strings.Contains(client, "androidtv")
}

func (i *instance) embyNativeHome(r *http.Request) bool {
	return i.protocol == "emby" && embyNativeHomeClient(device(r))
}

// embyHomeLanguage is the viewer's language for row titles: the app's
// Accept-Language, else the catalog language.
func (i *instance) embyHomeLanguage(r *http.Request) string {
	if lang := strings.TrimSpace(r.Header.Get("Accept-Language")); lang != "" {
		return lang
	}
	if i.host.MetadataLanguage != nil {
		return i.host.MetadataLanguage()
	}
	return ""
}

var embyHomeTitlesFR = map[string]string{
	"Continue Watching": "Reprendre la lecture",
	"Up Next":           "Séries à suivre",
	"Next Up":           "Séries à suivre",
	"Top 10 Today":      "Top 10 du jour",
	"Top 10 for You":    "Top 10 pour vous",
	"For You":           "Pour vous",
	"My Media":          "Mes médias",
}

// embyHomeTitle translates a row title for a French-speaking viewer. A title
// without a translation, such as one renamed in the Designer, is kept.
func embyHomeTitle(language, title string) string {
	primary := strings.ToLower(strings.TrimSpace(language))
	if cut, _, found := strings.Cut(primary, ","); found {
		primary = cut
	}
	if cut, _, found := strings.Cut(primary, ";"); found {
		primary = cut
	}
	if cut, _, found := strings.Cut(primary, "-"); found {
		primary = cut
	}
	if primary != "fr" {
		return title
	}
	if translated := embyHomeTitlesFR[title]; translated != "" {
		return translated
	}
	return title
}

// embyHomeShelf reports whether a Designer row belongs on the native Emby
// home screen: activity rows and the ranked Top 10.
func embyHomeShelf(shelf personalShelf) bool {
	switch shelf.row.Purpose {
	case frontend.RowContinue, frontend.RowNextUp:
		return true
	}
	return shelf.row.RankedTop10
}

func (i *instance) embyNativeHomeSections(w http.ResponseWriter, r *http.Request, v *frontend.Viewer) {
	lang := i.embyHomeLanguage(r)
	sections := []any{}
	add := func(sectionType, collectionID, name, sortBy string) {
		id := collectionID
		if id == "" {
			id = homeSectionID(sectionType, "")
		}
		section := map[string]any{"Id": id, "SectionType": sectionType, "Name": name}
		if collectionID != "" {
			section["CollectionId"] = collectionID
		}
		if sortBy != "" {
			section["SortBy"] = sortBy
			section["SortOrder"] = "Descending"
		}
		sections = append(sections, section)
	}
	designer := false
	if i.hasDesignerHome() {
		for _, shelf := range i.loadedPersonalShelves(r.Context(), v, device(r)) {
			if embyHomeShelf(shelf) {
				designer = true
				add("latestmedia", shelf.wireID, embyHomeTitle(lang, shelf.name), "")
			}
		}
	}
	if !designer {
		add("resume", "", embyHomeTitle(lang, "Continue Watching"), "")
		add("nextup", "", embyHomeTitle(lang, "Up Next"), "")
	}
	views, err := i.host.Experience.Views(r.Context(), v)
	if err != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	excluded := map[string]bool{}
	if stored, ok := i.storedUserConfig(r, v); ok {
		if list, ok := stored["LatestItemsExcludes"].([]any); ok {
			for _, item := range list {
				if s, ok := item.(string); ok && s != "" {
					excluded[strings.ToLower(strings.ReplaceAll(s, "-", ""))] = true
				}
			}
		}
	}
	for _, view := range views {
		if view.Type == "livetv" || view.Type == "boxsets" {
			continue
		}
		n, err := ids.ParseDecimal(view.ID)
		if err != nil || ids.PersonalView(n) {
			continue
		}
		if view.Type != "movie" && view.Type != "show" && view.KindKey == "" {
			continue
		}
		id, err := ids.GUID(ids.View, n)
		if err != nil || excluded[strings.ToLower(strings.ReplaceAll(id, "-", ""))] {
			continue
		}
		// A catalogue library holds every title of its kind; popularity
		// is a more useful home row than the order titles were added in.
		add("latestmedia", id, view.Name, "Popularity")
	}
	add("smalllibrarytiles", "", embyHomeTitle(lang, "My Media"), "")
	jsonReply(w, sections)
}

// embySectionItems answers GET /Users/{userId}/Sections/{sectionId}/Items,
// which Emby for Android TV calls to fill a home row. A library or Designer
// row is the same listing as /Users/{userId}/Items?ParentId={sectionId}.
func (i *instance) embySectionItems(w http.ResponseWriter, r *http.Request) {
	v, _, err := i.viewer(r)
	if err != nil || v == nil {
		http.Error(w, "Unauthorized", 401)
		return
	}
	sectionID := r.PathValue("sectionId")
	if sectionID == homeSectionID("resume", "") {
		i.libraryActivity(w, r, false)
		return
	}
	q := r.URL.Query()
	q.Set("ParentId", sectionID)
	ctx := r.Context()
	if n, err := ids.ParseGUID(ids.View, sectionID); err == nil && ids.PersonalView(n) {
		// A Designer row keeps its own order, and its posters stay plain:
		// the app reloads each item on focus with its plain poster, and a
		// ranked one switched to it as soon as it was selected.
		q.Del("SortBy")
		q.Del("SortOrder")
		ctx = context.WithValue(ctx, plainRowArtworkKey{}, true)
	}
	u := *r.URL
	u.RawQuery = q.Encode()
	next := r.WithContext(ctx)
	next.URL = &u
	i.items(w, next)
}

type plainRowArtworkKey struct{}

func plainRowArtwork(r *http.Request) bool {
	plain, _ := r.Context().Value(plainRowArtworkKey{}).(bool)
	return plain
}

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
