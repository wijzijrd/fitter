package strava_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/fitter/svc/internal/strava"
)

// The client secret and refresh token travel in the body, so a failed request's
// error (which quotes the URL, and ends up in logs) never carries them.
func TestTokenRequest_SecretsStayOutOfURL(t *testing.T) {
	var gotQuery string
	var gotBody url.Values
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_ = r.ParseForm()
		gotBody = r.PostForm
		_, _ = w.Write([]byte(`{"access_token":"a","refresh_token":"r","expires_at":1}`))
	}))
	c := strava.NewClient(strava.Config{ClientID: "id", ClientSecret: "client-secret", AuthBaseURL: fake.URL})

	if _, err := c.RefreshAccessToken(context.Background(), "refresh-token"); err != nil {
		t.Fatal(err)
	}
	if gotQuery != "" {
		t.Fatalf("query string = %q, want empty", gotQuery)
	}
	if gotBody.Get("client_secret") != "client-secret" || gotBody.Get("refresh_token") != "refresh-token" {
		t.Fatalf("form body = %v, want client_secret and refresh_token", gotBody)
	}

	fake.Close()
	_, err := c.RefreshAccessToken(context.Background(), "refresh-token")
	if err == nil {
		t.Fatal("want a transport error once the server is gone")
	}
	if msg := err.Error(); strings.Contains(msg, "client-secret") || strings.Contains(msg, "refresh-token") {
		t.Fatalf("transport error leaks a secret: %s", msg)
	}
}
