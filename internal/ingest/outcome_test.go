package ingest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"discover/internal/config"
	"discover/internal/db"
	"discover/internal/model"
	"discover/internal/scheduler"
	"discover/internal/store"
)

type outcomeStore struct {
	*store.Store
	candidates []store.MetadataCandidate
	writeErr   error
	recorded   []int64
}

func (s *outcomeStore) ListMetadataCandidates(context.Context, float64, float64, int, int) ([]store.MetadataCandidate, error) {
	return s.candidates, nil
}

func (s *outcomeStore) RecordMetadata(_ context.Context, id int64, image string, date time.Time) (bool, bool, error) {
	s.recorded = append(s.recorded, id)
	return image != "", !date.IsZero(), s.writeErr
}

func TestRunOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name, outcome string
		topics        int
		wantErr       bool
	}{
		{"disabled", "skipped", 0, false},
		{"clean-empty", "completed", 1, false},
		{"publisher", "warnings", 1, false},
		{"provider", "warnings", 1, false},
		{"degraded-empty", "partial", 2, true},
		{"outage", "failed", 1, true},
		{"write", "partial", 1, true},
		{"cancel", "failed", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := db.Open(filepath.Join(t.TempDir(), "outcomes.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			st := &outcomeStore{Store: store.New(d)}
			ctx := t.Context()
			if err := st.Prepare(ctx, 50); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < tc.topics; i++ {
				if err := st.UpsertTopic(ctx, model.Topic{Query: fmt.Sprintf("private%d", i), Weight: 10, Enabled: true}); err != nil {
					t.Fatal(err)
				}
			}
			search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case tc.name == "outage":
					w.WriteHeader(503)
				case tc.name == "clean-empty":
					fmt.Fprint(w, `{"results":[]}`)
				case tc.name == "degraded-empty" && r.URL.Query().Get("q") == "private0":
					fmt.Fprint(w, `{"results":[],"unresponsive_engines":[["provider","error"]]}`)
				case tc.name == "provider":
					fmt.Fprint(w, `{"results":[{"title":"Test","url":"https://publisher.test/a"}],"unresponsive_engines":[["provider","error"]]}`)
				default:
					fmt.Fprint(w, `{"results":[{"title":"Test","url":"https://publisher.test/a"}]}`)
				}
			}))
			defer search.Close()
			publisher := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
			defer publisher.Close()
			if tc.name == "publisher" || tc.name == "write" {
				st.candidates = []store.MetadataCandidate{{ID: 1, URL: "http://publisher.test/a"}}
				if tc.name == "write" {
					st.writeErr = errors.New("private database detail")
				}
			}
			s := New(config.Config{SearxngInstances: []string{search.URL}, DateRefreshMaxPerRun: 1, DedupeTitleKeyChars: 50}, st.Store)
			s.store = st
			s.articleClient = articleTestClient(t, publisher.Listener.Addr().String())
			sched := scheduler.New("00:00", 0, s)
			defer sched.Shutdown()
			if tc.name == "cancel" {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			err = sched.RunNow(ctx)
			state := sched.Snapshot()
			got := state.LastResult
			if got.Outcome != tc.outcome || (err != nil) != tc.wantErr || (state.LastError != "") != tc.wantErr || (got.Failures > 0) != tc.wantErr {
				t.Fatal(got, state.LastError, err)
			}
			if tc.name == "clean-empty" && (got.EmptyTopics != 1 || got.DegradedEmpty != 0) {
				t.Fatal(got)
			}
			if tc.name == "publisher" && (got.MetadataWarnings != 1 || got.MetadataForbidden != 1 || got.MetadataRequests != 1 || len(st.recorded) != 1) {
				t.Fatal(got)
			}
			if tc.name == "provider" && (got.EngineWarningPages != 8 || got.FetchedEntries != 1) {
				t.Fatal(got)
			}
			if tc.name == "degraded-empty" && (got.FailedTopics != 1 || got.DegradedEmpty != 1 || got.EmptyTopics != 0 || got.FetchedEntries != 1) {
				t.Fatal(got)
			}
			if tc.name == "write" && !strings.Contains(state.LastError, "metadata_update=1") {
				t.Fatal(state)
			}
			if tc.name == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if strings.Contains(state.LastError+strings.Join(s.LastProgressMessages(2), " "), "private") {
				t.Fatal("private details in progress")
			}
		})
	}
}

func TestMetadataRateLimitSkipsHostEvenOnRedirect(t *testing.T) {
	var limitedHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/limited":
			limitedHits.Add(1)
			w.WriteHeader(429)
		case "/redirect":
			http.Redirect(w, r, "http://publisher.test/limited", 302)
		default:
			fmt.Fprint(w, `<script type="application/ld+json">{"@type":"NewsArticle","image":"/cover","datePublished":"2025-01-01"}</script>`)
		}
	}))
	defer server.Close()
	st := &outcomeStore{candidates: []store.MetadataCandidate{
		{ID: 1, URL: "http://publisher.test/limited"},
		{ID: 2, URL: "http://PUBLISHER.test/limited"},
		{ID: 3, URL: "http://other.test/redirect"},
		{ID: 4, URL: "http://other.test/ok"},
	}}
	s := New(config.Config{}, nil)
	s.store = st
	s.articleClient = articleTestClient(t, server.Listener.Addr().String())
	for i := 1; i <= 2; i++ {
		var report model.IngestResult
		st.recorded = nil
		if err := s.refreshMissingMetadata(t.Context(), &report); err != nil {
			t.Fatal(err)
		}
		if report.MetadataRequests != 2 || report.MetadataWarnings != 1 || report.MetadataLimited != 1 || report.MetadataDeferred != 2 || report.ImagesFilled != 1 || report.DatesFilled != 1 || limitedHits.Load() != int32(i) || fmt.Sprint(st.recorded) != "[1 4]" {
			t.Fatal(report, limitedHits.Load(), st.recorded)
		}
	}
}
