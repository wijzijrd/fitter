package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fitter/svc/internal/db"
	"github.com/fitter/svc/internal/dbtest"
	"github.com/fitter/svc/internal/ingest"
	"github.com/fitter/svc/internal/strava"
)

// Anyone can POST a webhook event, so a delete only lands once Strava itself no longer
// has the activity, and only on the owner's own row.
func TestWebhookDelete_OnlyWhenGoneOnStrava(t *testing.T) {
	conn, q := dbtest.New(t)
	ctx := context.Background()

	// Strava has activity 100 until it's deleted there; everything else is a 404.
	var deletedOnStrava atomic.Bool
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/activities/100" || deletedOnStrava.Load() {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"id":100,"type":"Run","sport_type":"Run","start_date":"2026-01-01T00:00:00Z"}`))
	}))
	t.Cleanup(fake.Close)
	d := &Deps{Queries: q, Strava: strava.NewClient(strava.Config{APIBaseURL: fake.URL})}

	for _, u := range []struct {
		id                string
		athlete, activity int64
	}{{"me", 1, 100}, {"rival", 2, 200}} {
		if _, err := q.UpsertUserByStravaID(ctx, db.UpsertUserByStravaIDParams{
			ID: u.id, StravaAthleteID: u.athlete, Name: u.id, AccessToken: "a", RefreshToken: "r",
			TokenExpiresAt: time.Now().Add(time.Hour).Unix(), CreatedAt: time.Now().Unix(),
		}); err != nil {
			t.Fatal(err)
		}
		a := strava.Activity{ID: u.activity, Type: "Run", SportType: "Run", StartDate: "2026-01-01T00:00:00Z"}
		if err := ingest.UpsertActivity(ctx, q, u.id, a); err != nil {
			t.Fatal(err)
		}
	}
	exists := func(activity int64) bool {
		t.Helper()
		var n int
		if err := conn.QueryRowContext(ctx, `SELECT count(*) FROM activities WHERE strava_activity_id = $1`, activity).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}

	d.processActivityEvent(1, 100, "delete")
	if !exists(100) {
		t.Fatal("forged delete removed an activity Strava still has")
	}
	d.processActivityEvent(1, 200, "delete")
	if !exists(200) {
		t.Fatal("delete under one athlete removed another user's activity")
	}

	deletedOnStrava.Store(true)
	d.processActivityEvent(1, 100, "delete")
	if exists(100) {
		t.Fatal("real delete left the activity in place")
	}
}
