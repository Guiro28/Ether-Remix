package alko

import (
	"testing"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/pse/releasedb"
	"github.com/braedonsaunders/ether/internal/releaseparse"
)

func TestAlkoLabels(t *testing.T) {
	e := newEnv(t)
	e.catalog("show", 9, "Les Experts")
	e.catalog("movie", 42, "Un film")
	other := e.catalog("show", 10, "Une autre série")
	if _, err := e.db.Exec("INSERT INTO catalog_titles(key,type,show_tmdb,season,child_count) VALUES(?,'season',9,2,5)", core.SeasonKey(9, 2)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		title, name string
		want        bool
	}{
		{"Les Experts", "Les.Experts.02E05.Titre.mkv", true},
		{"Les Experts", "Les.Experts.02E05.Titre.H.264.mkv", true},
		{"Les Experts", "Les.Experts.02E05.Titre.H.265.mkv", true},
		{"Les Experts", "Les.Experts.02E05.Titre.H.265.06.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.Partie.7.1.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.Episode.5.1.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.Saison.2.0.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.et.5.1.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.DDP5.1.H.265.mkv", true},
		{"Les Experts", "Les.Experts.02E05-06.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.06-07.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre - 1071 [1080p].mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre - 06.mkv", false},
		{"Columbo", "Columbo.Edition.2023.S02E05.Titre - 1071 [1080p].mkv", false},
		{"1923", "1923.S02E05.Titre (1071) 1080p.mkv", false},
		{"1923", "1923.S02E05.Titre [06] 1080p.mkv", false},
		{"Les Experts", "Les.Experts.02E05.Titre.06–07.mkv", false},
		{"Columbo", "Columbo.Edition.2023.S02E05.Titre.06-07.mkv", false},
		{"Les Experts", "Les.Experts.02E05.E06.mkv", false},
		{"Les Experts", "Les.Experts.02E05.S02E06.mkv", false},
		{"Les Experts", "Les.Experts.02E05 et 06.mkv", false},
		{"Les Experts", "Les.Experts.02E05.a.06.mkv", false},
		{"Les Experts", "Les.Experts.02E05.2018.mkv", false},
		{"Les Experts", "Les.Experts.02E05b.mkv", false},
		{"Les Experts", "Les.Experts.02E06.mkv", false},
		{"Les Experts", "Les.Experts.03E05.mkv", false},
		{"Les Experts", "Experts.02E05.mkv", false},
		{"Les Experts", "Les.Experts.Miami.02E05.mkv", false},
		{"Les Experts", "Les.ExpertsS02E05.MULTi.mkv", true},
		{"Les Experts", "Les.Experts.S02E05FRENCH.mkv", true},
		{"Les Experts", "Les.Experts.S02E05MULTi.mkv", true},
		{"Les Experts", "Les.Experts.S02E05Final.mkv", true},
		{"Les Experts", "Les.Experts.S02E05E06.mkv", false},
		{"Les Experts", "Les.Experts.S02E05.MULTi.S02E06.mkv", false},
		{"1923", "1923.S02E05.1080p.mkv", true},
		{"1899", "1899 S02E05 1080P MULTI", true},
		{"1899", "1899.S02E05.MULTi.1080p.WEB.DDP5.1.x264.mkv", true},
		{"1923", "1923 - S02E05 - La guerre est déclarée 2160p.x265.mkv", true},
		{"Les Experts", "Les.Experts.02E05.Titre.EP06.mkv", false},
		{"1923", "1923.1998.S02E05.mkv", false},
		{"1923", "1923.S02E05.2018.mkv", false},
		{"1923", "1923.S02E05-06.mkv", false},
		{"1923", "1923.S02E05 - 205.mkv", false},
		{"1971 The Year", "1971 The Year S02E05 2160P", true},
		{"1971 The Year", "1971.S02E05.1080p.mkv", false},
		{"Columbo", "Columbo.Edition.2023.S02E05.mkv", true},
		{"Columbo", "Columbo.Édition.2023.S02E05.mkv", true},
		{"Columbo", "Columbo.2023.S02E05.mkv", false},
		{"Columbo", "Columbo.Edition.1999.S02E05.mkv", false},
		{"Columbo", "Columbo.Edition.2023.S02E05.S02E06.mkv", false},
		{"Un film", "Un.Film.2020.DTS.5.1x265.mkv", true},
		{"Un film", "Un.Film.2020.DTS.5.1x265 - 1071 [1080p].mkv", false},
		{"Un film", "Un.Film.2020.TrueHD.7.1x265.mkv", true},
		{"Un film", "Un.Film.2019.DTS.5.1x265.mkv", false},
		{"Un film", "Autre.2020.DTS.5.1x265.mkv", false},
		{"Un film", "Un.Film.2020.S01E01.DTS.5.1x265.mkv", false},
		{"Un film", "Un.Film.2020.1x265.mkv", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := episode(1, 9, 2, 5, c.name)
			q := core.SearchRequest{Title: c.title, Year: 2020, Type: core.TypeEpisode, Season: 2, Episode: 5, IDs: core.IDs{TMDB: 9}, SeriesIdentityChecked: true}
			if c.title == "Un film" {
				f = movie(1, 42, c.name)
				q.Type = core.TypeMovie
				q.IDs.TMDB = 42
			}
			if _, err := e.db.Exec("UPDATE catalog_titles SET title=? WHERE type='show' AND tmdb_id=9", c.title); err != nil {
				t.Fatal(err)
			}
			r, ok := releasedb.AlkoRelease(releasedb.AlkoFile{ID: "a", Name: c.name, Size: 1, URL: "https://alldebrid.com/f/fixture", Kind: f.Kind, TMDB: q.IDs.TMDB, Season: q.Season, Episode: q.Episode}, true)
			if !ok {
				t.Fatal("release")
			}
			var a releasedb.AlkoEvidence
			if err := a.Bind(t.Context(), e.db, q, &r); err != nil {
				t.Fatal(err)
			}
			if got := r.AlkoEpisode == 5 || r.AlkoAudioCodec; got != c.want {
				t.Fatalf("correction=%v, motif=%s", got, releaseparse.AssociationReason(q, r))
			}
			if c.want && releaseparse.AssociationReason(q, r) != "" {
				t.Fatal("refus après correction")
			}
			if r.AlkoEpisode > 0 {
				q.Episode++
				if releaseparse.AssociationReason(q, r) != "episode_conflict" {
					t.Fatal("autre épisode accepté")
				}
			}
		})
	}
	if _, err := e.db.Exec("INSERT INTO catalog_alt_titles(key,title) VALUES(?, 'Les Experts')", other); err != nil {
		t.Fatal(err)
	}
	e.f.put(episode(1, 9, 2, 5, "Les.Experts.02E05.mkv"), "I")
	e.mustSync()
	if e.svc.Status(t.Context()).Published != 0 {
		t.Fatal("homonyme accepté")
	}
}

func TestAlkoLabelsSync(t *testing.T) {
	e := newEnv(t)
	e.catalog("show", 9, "Les Experts")
	e.catalog("movie", 42, "Un film")
	other := e.catalog("show", 10, "Une autre série")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.db.Exec(sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO catalog_titles(key,type,show_tmdb,season,child_count) VALUES(?,'season',9,2,4)", core.SeasonKey(9, 2))
	e.f.put(episode(1, 9, 2, 5, "Les.Experts.02E05.mkv"), "I")
	e.f.put(movie(2, 42, "Un.Film.2020.DTS.5.1x265.mkv"), "I")
	check := func(n int) {
		t.Helper()
		e.mustSync()
		st := e.svc.Status(t.Context())
		if int(st.Published) != n || int(st.Rejected) != 2-n {
			t.Fatalf("attendu %d, obtenu %+v", n, st)
		}
	}
	check(1)
	before := e.f.calls["/api/alko/v1/catalogue"]
	exec("UPDATE catalog_titles SET child_count=5 WHERE type='season'")
	check(2)
	q := core.SearchRequest{Type: core.TypeEpisode, Title: "Les Experts", Year: 2020, IDs: core.IDs{TMDB: 9}, Season: 2, Episode: 5}
	results, err := e.svc.Search(t.Context(), q)
	if err != nil || len(results) != 1 || results[0].AlkoEpisode != 5 {
		t.Fatalf("recherche %d %v", len(results), err)
	}
	exec("INSERT INTO catalog_alt_titles(key,title) VALUES(?, 'Les Experts')", other)
	check(1)
	exec("DELETE FROM catalog_alt_titles")
	check(2)
	exec("UPDATE catalog_titles SET title='Experts' WHERE type='show' AND tmdb_id=9")
	check(1)
	check(1)
	exec("UPDATE catalog_titles SET title='Les Experts' WHERE type='show' AND tmdb_id=9")
	check(2)
	exec("UPDATE catalog_titles SET year=0 WHERE type='movie'")
	check(1)
	exec("UPDATE catalog_titles SET year=2020 WHERE type='movie'")
	check(2)
	exec("UPDATE pse_alko_files SET pub=2,pub_reason=CASE kind WHEN 'movie' THEN 'media_type_conflict' ELSE 'episode_conflict' END,label_state=0")
	exec(retryLabelsSQL())
	check(2)
	check(2)
	if before != e.f.calls["/api/alko/v1/catalogue"] || e.count("SELECT count(*) FROM pse_alko_files WHERE label_state=1") != 2 {
		t.Fatal("relecture ou perte de preuve")
	}
}
