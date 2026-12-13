package mediabrowser

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/frontendtest"
	"github.com/braedonsaunders/ether/internal/frontend/kit/ids"
)

func TestEmbyAndroidTVHomeSections(t *testing.T) {
	viewer := &frontend.Viewer{ID: 1}
	identity := frontendtest.Identity{ResolveFunc: func(_ context.Context, token string) (*frontend.Viewer, error) {
		if token != "valid" {
			return nil, errors.New("denied")
		}
		return viewer, nil
	}}
	experience := frontendtest.Experience{ViewsFunc: func(context.Context, *frontend.Viewer) ([]frontend.View, error) {
		return []frontend.View{{ID: "1", Name: "Films", Type: "movie"}, {ID: "2", Name: "Séries", Type: "show"}, {ID: "3", Name: "Music", Type: "music"}}, nil
	}}
	host := frontend.Host{Identity: identity, Experience: experience, MetadataLanguage: func() string { return "fr-FR" }}
	inst, err := (Emby{MachineID: "test"}).Mount(context.Background(), host)
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close(context.Background())
	call := func(path, token, client string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			r.Header.Set("X-Emby-Token", token)
		}
		if client != "" {
			r.Header.Set("X-Emby-Client", client)
			r.Header.Set("X-Emby-Device-Id", "device-1")
		}
		w := httptest.NewRecorder()
		inst.Handler().ServeHTTP(w, r)
		return w
	}
	uid, _ := ids.GUID(ids.User, 1)
	movies, _ := ids.GUID(ids.View, 1)
	shows, _ := ids.GUID(ids.View, 2)

	w := call("/Users/"+uid+"/HomeSections", "valid", "AndroidTv")
	if w.Code != http.StatusOK {
		t.Fatalf("HomeSections: %d %s", w.Code, w.Body)
	}
	// Emby for Android TV decodes a bare HomeSection array.
	var sections []struct {
		Id, SectionType, CollectionId, Name, SortBy string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &sections); err != nil {
		t.Fatalf("not a bare array: %v %s", err, w.Body)
	}
	want := []struct{ sectionType, collectionID, name, sortBy string }{
		{"resume", "", "Reprendre la lecture", ""},
		{"nextup", "", "Séries à suivre", ""},
		{"latestmedia", movies, "Films", "Popularity"},
		{"latestmedia", shows, "Séries", "Popularity"},
		{"smalllibrarytiles", "", "Mes médias", ""},
	}
	if len(sections) != len(want) {
		t.Fatalf("sections %+v", sections)
	}
	for n, section := range sections {
		if section.SectionType != want[n].sectionType || section.CollectionId != want[n].collectionID || section.Name != want[n].name || section.SortBy != want[n].sortBy {
			t.Fatalf("section %d: %+v, want %+v", n, section, want[n])
		}
		if section.Id == "" {
			t.Fatalf("section %d has no id", n)
		}
	}

	// Emby Theater and Emby Web keep the generic query result.
	w = call("/Users/"+uid+"/HomeSections", "valid", "Emby Theater")
	var generic struct {
		Items            []struct{ SectionType string }
		TotalRecordCount int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &generic); err != nil || generic.TotalRecordCount == 0 || generic.Items[0].SectionType != "SmallLibraryTiles" {
		t.Fatalf("Emby Theater HomeSections: %v %s", err, w.Body)
	}

	// The row listing route exists and is authenticated.
	if w := call("/Users/"+uid+"/Sections/"+movies+"/Items", "", "Emby for Android TV"); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated section items: %d %s", w.Code, w.Body)
	}
	if w := call("/Users/"+uid+"/Sections/"+movies+"/Items", "valid", "Emby for Android TV"); w.Code == http.StatusNotFound || w.Code == http.StatusMethodNotAllowed {
		t.Fatalf("section items: %d %s", w.Code, w.Body)
	}
}

func TestEmbyNativeHomeClient(t *testing.T) {
	for client, want := range map[string]bool{
		"AndroidTv": true, "Emby for Android TV": true, "Android TV": true,
		"Emby Theater": false, "Emby Web": false, "Infuse-Direct": false, "": false,
	} {
		if got := embyNativeHomeClient(frontend.Device{Client: client}); got != want {
			t.Errorf("embyNativeHomeClient(%q) = %v, want %v", client, got, want)
		}
	}
}

func TestEmbyHomeTitle(t *testing.T) {
	for _, tc := range []struct{ lang, in, want string }{
		{"fr-FR,fr;q=0.9", "Continue Watching", "Reprendre la lecture"},
		{"fr", "Top 10 Today", "Top 10 du jour"},
		{"fr", "Mes favoris", "Mes favoris"},
		{"en-US", "Continue Watching", "Continue Watching"},
		{"", "Up Next", "Up Next"},
	} {
		if got := embyHomeTitle(tc.lang, tc.in); got != tc.want {
			t.Errorf("embyHomeTitle(%q, %q) = %q, want %q", tc.lang, tc.in, got, tc.want)
		}
	}
}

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
