package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArtURL(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/oauth2/applications/42/assets" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`[{"id":"900","type":1,"name":"cover_x"}]`))
	}))
	defer srv.Close()
	oldAPI, oldCache := discordAPI, artCache
	defer func() { discordAPI, artCache = oldAPI, oldCache }()
	discordAPI, artCache = srv.URL, map[string]map[string]string{}

	app := NewApp()
	if got, want := app.ArtURL("42", "cover_x"), discordCDN+"/app-assets/42/900.png"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := app.ArtURL("42", "missing"); got != "" {
		t.Errorf("unknown key: got %q", got)
	}
	if calls != 1 {
		t.Errorf("asset list fetched %d times, want 1", calls)
	}
	if got := app.ArtURL("7", "cover_x"); got != "" {
		t.Errorf("failed fetch: got %q", got)
	}
}
