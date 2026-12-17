package plex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/experience"
)

// gatedRecommender blocks HomeHubs while its gate is closed.
type gatedRecommender struct {
	*buildCountingRecommender
	mu   sync.Mutex
	gate chan struct{}
}

func (g *gatedRecommender) HomeHubs(ctx context.Context, u *core.User, n int) ([]core.Hub, error) {
	g.mu.Lock()
	gate := g.gate
	g.mu.Unlock()
	if gate != nil {
		<-gate
	}
	return g.buildCountingRecommender.HomeHubs(ctx, u, n)
}

func (g *gatedRecommender) close() chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.gate = make(chan struct{})
	return g.gate
}

// TestHomeBuildOutlivesClient pins that a Home screen a client gave up on
// is still built and stored, that requests sent together share one build,
// and that a slow rebuild is answered with the viewer's previous screen.
func TestHomeBuildOutlivesClient(t *testing.T) {
	defer func(d time.Duration) { homeStaleWait = d }(homeStaleWait)
	homeStaleWait = 100 * time.Millisecond
	var mu sync.Mutex
	rev := experience.HomeRevision{}
	var rec *gatedRecommender
	f := newFixture(func(d *testServerDeps) {
		rec = &gatedRecommender{buildCountingRecommender: &buildCountingRecommender{fakeRecommender: d.Recommender.(*fakeRecommender)}}
		d.Recommender = rec
		d.HomeCache = &testHomeCache{Revision: func(context.Context, *core.User) (experience.HomeRevision, error) {
			mu.Lock()
			defer mu.Unlock()
			return rev, nil
		}}
	})
	defer f.srv.Close()
	const target = "/hubs/promoted?count=12"
	hdr := map[string]string{"Accept": "application/json", "X-Plex-Product": "Plex for Android (TV)", "X-Plex-Platform": "Android"}
	send := func(ctx context.Context) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, target, nil).WithContext(ctx)
		req.RemoteAddr = "192.168.1.50:51000"
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		req.Header.Set("X-Plex-Token", ownerToken)
		req.Header.Set("X-Plex-Client-Identifier", "tv")
		w := httptest.NewRecorder()
		f.srv.ServeHTTP(w, req)
		return w
	}

	// Two requests arrive while the build is blocked; both give up.
	gate := rec.close()
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			send(ctx)
		}()
	}
	wg.Wait()
	rec.mu.Lock()
	rec.gate = nil
	rec.mu.Unlock()
	close(gate)
	deadline := time.Now().Add(5 * time.Second)
	var body string
	for time.Now().Before(deadline) {
		w := send(context.Background())
		body = w.Body.String()
		if w.Code == 200 && strings.Contains(body, "Trending build ") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(body, "Trending build 1") {
		t.Fatalf("the abandoned build was not stored: %s", body)
	}
	if n := rec.n.Load(); n != 1 {
		t.Fatalf("%d builds for requests of one screen, want 1", n)
	}

	// A viewer change with a slow build: the previous screen answers.
	mu.Lock()
	rev.Viewer = "watched-more"
	mu.Unlock()
	gate = rec.close()
	started := time.Now()
	w := send(context.Background())
	if took := time.Since(started); took > 2*time.Second {
		t.Fatalf("waited %s for a slow build", took)
	}
	if !strings.Contains(w.Body.String(), "Trending build 1") {
		t.Fatalf("not the previous screen: %s", w.Body.String())
	}
	rec.mu.Lock()
	rec.gate = nil
	rec.mu.Unlock()
	close(gate)
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if body = send(context.Background()).Body.String(); strings.Contains(body, "Trending build 2") {
			// A screen built under other access is never served stale.
			c := f.srv.homeCache()
			c.mu.Lock()
			var key string
			var stamp homeStamp
			for k, e := range c.entries {
				key, stamp = k, e.hard
			}
			c.mu.Unlock()
			u := ownerUser
			pr := &Request{User: &u}
			if f.srv.staleHome(key, pr, stamp) == nil {
				t.Fatal("no previous screen under the same access")
			}
			other := stamp
			other.access += "|library removed"
			if f.srv.staleHome(key, pr, other) != nil {
				t.Fatal("a previous screen was served after an access change")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the slow build was not stored: %s", body)
}
