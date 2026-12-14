package releasedb

import (
	"context"
	"database/sql"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/releaseparse"
)

var (
	episodeLabel   = regexp.MustCompile(`(?i)^(.+?)(s?)([0-9]{2})e([0-9]{2,3})(.*)$`)
	labelTail      = regexp.MustCompile(`(?i)^(?:$|[ ._-]+(?:\pL|(?:720|1080|2160)p\b)|(?:multi|french|final)(?:[ ._-]|$))`)
	numericRange   = regexp.MustCompile(`\d+[ ._]*[-–—][ ._]*\d+`)
	mediaTags      = regexp.MustCompile(`(?i)\b(?:[hx]\.26[45]|(?:ddp?|eac3|ac3|aac|dts|ma|truehd|(?:720|1080|2160)p)[ ._]?(?:[1257]\.1|2\.0))\b`)
	extraNumber    = regexp.MustCompile(`(?i)(?:(?:saison|[eé]pisode|season|partie|part|(?:^|[^\pL\d])(?:ep?|s|et|and|to))[ ._-]*\d|\d+e\d+|\d+x\d+|[+&]\s*\d)`)
	isolatedNumber = regexp.MustCompile(`\b\d+\b`)
	editionYear    = regexp.MustCompile(`(?i)[ ._-]+[eé]dition[ ._-]+((?:19|20)\d\d)$`)
	titleYear      = regexp.MustCompile(`^(?:18|19|20)\d\d(?: |$)`)
)

func episodeTitle(q core.SearchRequest, r core.Release) string {
	m := episodeLabel.FindStringSubmatch(r.Name)
	if m == nil || len(r.Info.AbsoluteEpisodes) > 0 || !labelTail.MatchString(m[5]) {
		return ""
	}
	// Une résolution porte un suffixe (1080p). Hors codec ou canaux audio,
	// un autre nombre isolé peut désigner un épisode ou une année.
	suffix := m[5]
	if numericRange.MatchString(suffix) || extraNumber.MatchString(suffix) || isolatedNumber.MatchString(mediaTags.ReplaceAllString(suffix, " ")) {
		return ""
	}
	s, _ := strconv.Atoi(m[3])
	e, _ := strconv.Atoi(m[4])
	if s != q.Season || e != q.Episode {
		return ""
	}
	prefix := strings.TrimRight(m[1], " ._-")
	if m[2] == "" && (prefix == m[1] || len(m[4]) != 2) {
		return ""
	}
	name := releaseparse.AlkoLabel(prefix)
	ed := editionYear.FindStringSubmatch(prefix)
	if ed != nil {
		y, _ := strconv.Atoi(ed[1])
		if y < q.Year || y != r.Info.Year || m[2] == "" {
			return ""
		}
		name = releaseparse.AlkoLabel(strings.TrimSuffix(prefix, ed[0]))
	} else if r.Info.Year != 0 && r.Info.Year != q.Year && (!titleYear.MatchString(name) || !strings.HasPrefix(name, strconv.Itoa(r.Info.Year))) {
		return ""
	}
	if name != releaseparse.AlkoLabel(q.Title) && name != releaseparse.AlkoLabel(q.OriginalTitle) {
		return ""
	}
	return name
}

type labelIndex map[string]int64
type labelKey struct{}
type labelLookup func() (labelIndex, error)

// Charger les titres et alias une seule fois par synchronisation, à la
// première ambiguïté. Une recherche indépendante lit son propre catalogue.
func WithAlkoLabels(ctx context.Context, db *sql.DB) context.Context {
	var lookup labelLookup = sync.OnceValues(func() (labelIndex, error) { return readLabels(ctx, db) })
	return context.WithValue(ctx, labelKey{}, lookup)
}

func readLabels(ctx context.Context, db *sql.DB) (labelIndex, error) {
	rows, err := db.QueryContext(ctx, `SELECT type,tmdb_id,title,original_title FROM catalog_titles WHERE type IN ('show','movie')
 UNION ALL SELECT c.type,c.tmdb_id,a.title,'' FROM catalog_alt_titles a JOIN catalog_titles c ON c.key=a.key WHERE c.type IN ('show','movie')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	idx := labelIndex{}
	for rows.Next() {
		var typ, t, o string
		var id int64
		if err := rows.Scan(&typ, &id, &t, &o); err != nil {
			return nil, err
		}
		for _, v := range []string{t, o} {
			if v == "" {
				continue
			}
			key := typ + " " + releaseparse.AlkoLabel(v)
			if old, ok := idx[key]; ok && old != id {
				idx[key] = 0
			} else {
				idx[key] = id
			}
		}
	}
	return idx, rows.Err()
}

func (a *AlkoEvidence) bindLabel(ctx context.Context, db *sql.DB, q core.SearchRequest, r *core.Release) error {
	// Une fiche temporairement incomplète doit rester éligible au rattrapage.
	if q.Type == core.TypeEpisode && !episodeLabel.MatchString(r.Name) {
		return nil
	}
	a.labelState = -1
	if q.Year <= 0 {
		return nil
	}
	typ := "show"
	var title string
	if q.Type == core.TypeMovie {
		typ = "movie"
		if !releaseparse.AlkoAudioCodec(q, *r) {
			return nil
		}
		title = releaseparse.AlkoLabel(r.Info.Title)
	} else {
		title = episodeTitle(q, *r)
	}
	if title == "" {
		return nil
	}
	if a.labels == nil {
		lookup, ok := ctx.Value(labelKey{}).(labelLookup)
		if !ok {
			lookup = func() (labelIndex, error) { return readLabels(ctx, db) }
		}
		var err error
		a.labels, err = lookup()
		if err != nil {
			return err
		}
	}
	if a.labels[typ+" "+title] != q.IDs.TMDB {
		return nil
	}
	if q.Type == core.TypeMovie {
		a.labelState = 1
		r.AlkoAudioCodec = true
		r.Info.Seasons = nil
		r.Info.Episodes = nil
		return nil
	}
	var count int
	err := db.QueryRowContext(ctx, `SELECT child_count FROM catalog_titles WHERE key=? AND type='season' AND show_tmdb=? AND season=?`, core.SeasonKey(q.IDs.TMDB, q.Season), q.IDs.TMDB, q.Season).Scan(&count)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if count >= q.Episode {
		a.labelState = 1
		r.AlkoSeason, r.AlkoEpisode = q.Season, q.Episode
	}
	return nil
}

// RetryAlkoLabels réexamine uniquement les noms ayant demandé une preuve
// locale (-1 pour une preuve manquante, 1 pour une preuve acquise). Seuls
// les changements repassent par la publication et les filtres du propriétaire.
func RetryAlkoLabels(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `SELECT f.playback_id,f.kind,f.tmdb,f.season,f.episode,f.filename,f.label_state,c.title,c.original_title,c.year
 FROM pse_alko_files f JOIN catalog_titles c ON c.key=f.tmdb+CASE f.kind WHEN 'movie' THEN ? ELSE ? END WHERE f.label_state<>0 AND f.pub_sig<>''`, core.MovieKey(0), core.ShowKey(0))
	if err != nil {
		return err
	}
	defer rows.Close()
	type item struct {
		id, kind, name string
		state          int
		q              core.SearchRequest
	}
	var list []item
	for rows.Next() {
		var x item
		if err := rows.Scan(&x.id, &x.kind, &x.q.IDs.TMDB, &x.q.Season, &x.q.Episode, &x.name, &x.state, &x.q.Title, &x.q.OriginalTitle, &x.q.Year); err != nil {
			return err
		}
		list = append(list, x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var a AlkoEvidence
	changed := map[string]core.RatingKey{}
	for _, x := range list {
		q := x.q
		key := core.ShowKey(q.IDs.TMDB)
		q.Type = core.TypeEpisode
		if x.kind == "movie" {
			key = core.MovieKey(q.IDs.TMDB)
			q.Type = core.TypeMovie
		}
		a.labelState = 0
		r := core.Release{Name: x.name, Info: releaseparse.Parse(x.name)}
		if err := a.bindLabel(ctx, db, q, &r); err != nil {
			return err
		}
		if a.labelState != x.state {
			changed[x.id] = key
		}
	}
	if len(changed) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for id, key := range changed {
		if _, err = tx.ExecContext(ctx, "UPDATE pse_alko_files SET pub_sig='' WHERE playback_id=?", id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE pse_alko_checked SET checked_at=-1 WHERE title_key=?", key); err != nil {
			return err
		}
	}
	return tx.Commit()
}
