package releasedb

import (
	"context"
	"database/sql"
	"regexp"
	"strconv"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/releaseparse"
)

// AlkoEvidence est limité à un lot de publication ou une recherche.
type AlkoEvidence struct {
	labelState int
	labels     labelIndex
	seasons    map[core.RatingKey]int
	movies     map[int]map[string]bool
}

var frenchEpisode = regexp.MustCompile(`(?i)(?:^|[^\pL\d])saison[ ._-]*([0-9]{1,3})[ ._-]+[eé]pisode[ ._-]*([0-9]{1,4})(?:$|[^\pL\d])`)
var ambiguousEpisode = regexp.MustCompile(`(?i)(?:saison|[eé]pisode|\bs\d+e\d+|\be\d+|\d+\s*[-+&]\s*\d+|\d+\s*(?:et|à)\s*\d+)`)

func frenchNumber(name string, season, episode int) bool {
	m := frenchEpisode.FindStringSubmatch(name)
	if m == nil || len(ambiguousEpisode.FindAllString(name, 3)) != 2 {
		return false
	}
	s, _ := strconv.Atoi(m[1])
	e, _ := strconv.Atoi(m[2])
	return s == season && e == episode
}

// Bind complète uniquement les fichiers du miroir dont l'identité est confirmée.
// Les numéros retenus accompagnent la référence jusqu'à la reprise de lecture.
func (a *AlkoEvidence) Bind(ctx context.Context, db *sql.DB, q core.SearchRequest, r *core.Release) error {
	a.labelState = 0
	if !releaseparse.TrustedAlkoAssociation(q, *r) || r.AlkoEpisode > 0 {
		return nil
	}
	info := releaseparse.PSETitleWithNumber(r.Info, append([]string{q.Title, q.OriginalTitle, q.EnglishTitle}, q.AlternativeTitles...)...)
	if q.Type == core.TypeMovie {
		if len(info.Episodes) > 0 {
			return a.bindLabel(ctx, db, q, r)
		}
		if !releaseparse.AlkoAdjacentMovie(q, info) {
			return nil
		}
		names, ok := a.movies[info.Year]
		if !ok {
			rows, err := db.QueryContext(ctx, `SELECT title,original_title FROM catalog_titles WHERE type='movie' AND year=?`, info.Year)
			if err != nil {
				return err
			}
			defer rows.Close()
			names = map[string]bool{}
			for rows.Next() {

				var t, o string
				if err := rows.Scan(&t, &o); err != nil {
					return err
				}
				for _, v := range []string{t, o} {
					n := releaseparse.NormalizeTitle(v)
					names[n] = true
				}
			}
			if err := rows.Err(); err != nil {
				return err
			}
			if a.movies == nil {
				a.movies = map[int]map[string]bool{}
			}
			a.movies[info.Year] = names
		}
		if !names[releaseparse.NormalizeTitle(info.Title)] {
			r.AlkoMovieYear = q.Year
		}
		return nil
	}
	if q.Type != core.TypeEpisode || q.Season <= 0 || q.Season > 999 || q.Episode <= 0 || q.Episode > 9999 {
		return nil
	}
	fr := len(info.Episodes) == 0 && (len(info.Seasons) == 0 || len(info.Seasons) == 1 && info.Seasons[0] == q.Season) && frenchNumber(r.Name, q.Season, q.Episode)
	exact := !info.FullSeason && len(info.Seasons) == 1 && info.Seasons[0] == q.Season && len(info.Episodes) == 1 && info.Episodes[0] == q.Episode
	if !fr && !exact {
		if !info.FullSeason && len(info.Episodes) == 0 && len(info.Seasons) == 0 {
			return a.bindLabel(ctx, db, q, r)
		}
		return nil
	}
	y := releaseparse.PSEEpisodeSeriesYear(r.Name, info)
	if !releaseparse.SeriesYearMatches(y, q.Year) {
		key := core.SeasonKey(q.IDs.TMDB, q.Season)
		sy, ok := a.seasons[key]
		if !ok {
			err := db.QueryRowContext(ctx, `SELECT year FROM catalog_titles WHERE key=? AND type='season' AND show_tmdb=? AND season=?`, key, q.IDs.TMDB, q.Season).Scan(&sy)
			if err != nil && err != sql.ErrNoRows {
				return err
			}
			if a.seasons == nil {
				a.seasons = map[core.RatingKey]int{}
			}
			a.seasons[key] = sy
		}
		if sy == 0 || sy != y {
			if exact {
				return a.bindLabel(ctx, db, q, r)
			}
			return nil
		}
	} else if !fr {
		return nil
	}
	r.AlkoSeason, r.AlkoEpisode = q.Season, q.Episode
	return nil
}
