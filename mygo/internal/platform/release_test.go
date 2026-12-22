package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestReleaseFallsBackToWebOnRateLimit(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(api.Close)

	var web *httptest.Server
	web = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/"+Repo+"/releases/latest" {
			http.Redirect(w, r, web.URL+"/"+Repo+"/releases/tag/v3.3.0", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(web.Close)

	ver, page, found, err := latestReleaseFrom(context.Background(), api.URL, web.URL, "3.2.0")
	if err != nil || !found || ver != "3.3.0" || page != web.URL+"/"+Repo+"/releases/tag/v3.3.0" {
		t.Fatalf("got ver=%q page=%q found=%v err=%v", ver, page, found, err)
	}
}
