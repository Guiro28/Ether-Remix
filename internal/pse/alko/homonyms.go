package alko

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/releaseparse"
)

// Un import peut faire apparaître un homonyme après l'acceptation d'un film
// à un an près. Comparer les années voisines sans garder tout le catalogue.
func (s Store) movieConflicts(ctx context.Context) (map[int64][]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT tmdb_id,year,title,original_title FROM catalog_titles
 WHERE type='movie' AND year>0 AND tmdb_id>0 ORDER BY year,tmdb_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	conflicts := map[int64][]string{}
	var prev, current map[string][]int64
	var year int
	for rows.Next() {
		var id int64
		var y int
		var title, original string
		if err := rows.Scan(&id, &y, &title, &original); err != nil {
			return nil, err
		}
		if y != year {
			prev = nil
			if y == year+1 {
				prev = current
			}
			current = make(map[string][]int64)
			year = y
		}
		local := releaseparse.NormalizeTitle(title)
		for i, name := range []string{local, releaseparse.NormalizeTitle(original)} {
			if name == "" || i == 1 && name == local {
				continue
			}
			if len(prev[name]) > 0 {
				conflicts[id] = append(conflicts[id], strconv.Itoa(y-1)+":"+name)
				if len(current[name]) == 0 {
					for _, other := range prev[name] {
						conflicts[other] = append(conflicts[other], strconv.Itoa(y)+":"+name)
					}
				}
			}
			current[name] = append(current[name], id)
		}
	}
	return conflicts, rows.Err()
}

// La transaction conserve les fichiers à réexaminer même si le serveur
// redémarre avant la publication. Le journal distant reste intact.
func (s Store) retryMovieConflicts(ctx context.Context) error {
	current, err := s.movieConflicts(ctx)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(current)
	if err != nil {
		return err
	}
	old, err := s.get(ctx, "movie_conflicts")
	if err != nil || old == string(raw) {
		return err
	}
	var previous map[int64][]string
	if old != "" {
		if err := json.Unmarshal([]byte(old), &previous); err != nil {
			return err
		}
	}
	changed := map[int64]bool{}
	for id, v := range current {
		if !slices.Equal(v, previous[id]) {
			changed[id] = true
		}
	}
	for id := range previous {
		if _, ok := current[id]; !ok {
			changed[id] = true
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for id := range changed {
		if _, err := tx.ExecContext(ctx, `UPDATE pse_alko_files SET pub_sig='' WHERE kind='movie' AND tmdb=? AND (pub=1 OR pub_reason='year_conflict')`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE pse_alko_checked SET checked_at=-1 WHERE title_key=?`, core.MovieKey(id)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pse_state(k,v) VALUES('alko_movie_conflicts',?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, string(raw)); err != nil {
		return err
	}
	return tx.Commit()
}
