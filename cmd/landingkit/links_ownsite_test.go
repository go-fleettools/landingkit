package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// liveSite answers 404 to everything and records what it was asked: it is the
// site as it is BEFORE the change under test deploys.
func liveSite(t *testing.T) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	oldSleep := sleep
	sleep = func(time.Duration) {}
	t.Cleanup(func() { sleep = oldSleep })
	return srv, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), asked...)
	}
}

// A link to a file this change adds passes from the built directory, and the
// live site (which answers 404 until the change deploys) is not asked.
func TestOwnSiteURLPassesWhenTheFileIsBuilt(t *testing.T) {
	srv, asked := liveSite(t)
	dir := site(t, map[string]string{
		"index.html":                    `<a href="` + srv.URL + `/playground/announcements.json?v=1#x">a</a> <a href="` + srv.URL + `/">home</a> <a href="` + srv.URL + `/docs">docs</a> <a href="` + srv.URL + `/docs/">docs</a> <a href="` + srv.URL + `/a%20b.txt">sp</a>`,
		"playground/announcements.json": `{}`,
		"docs/index.html":               `page`,
		"a b.txt":                       `x`,
	})
	code, out, errs := links("-attempts", "1", "-site", srv.URL+"/", dir)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	if got := asked(); len(got) != 0 {
		t.Fatalf("the live site was asked %v\n%s", got, out)
	}
	if !strings.Contains(out, "  ok   built "+srv.URL+"/playground/announcements.json?v=1#x") {
		t.Fatalf("no built-file line in\n%s", out)
	}
}

// A mistyped path, a directory without an index and a path that climbs out of
// the directory are NOT built files: they are asked of the live site and fail.
func TestOwnSiteURLNotBuiltIsStillProbed(t *testing.T) {
	srv, asked := liveSite(t)
	dir := site(t, map[string]string{
		"index.html":                    `<a href="` + srv.URL + `/playground/announcement.json">typo</a> <a href="` + srv.URL + `/empty/">e</a> <a href="` + srv.URL + `/../secret.txt">up</a>`,
		"playground/announcements.json": `{}`,
		"empty/other.txt":               `x`,
	})
	code, out, errs := links("-attempts", "1", "-site", srv.URL+"/", dir)
	if code != 1 || strings.Count(out, "  FAIL 404") != 3 || !strings.Contains(errs, "3 link(s) or image(s) do not resolve") {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	if len(asked()) != 3 {
		t.Fatalf("asked %v", asked())
	}
}

// Without -site nothing is a built file: the old behaviour, unchanged.
func TestWithoutSiteTheLiveSiteIsAsked(t *testing.T) {
	srv, asked := liveSite(t)
	dir := site(t, map[string]string{
		"index.html": `<a href="` + srv.URL + `/f.json">f</a>`,
		"f.json":     `{}`,
	})
	code, out, errs := links("-attempts", "1", dir)
	if code != 1 || len(asked()) != 1 {
		t.Fatalf("exit %d asked %v\n%s%s", code, asked(), out, errs)
	}
}

// A URL on another host is never a built file, even when the same path exists.
func TestOtherHostIsNotOwnSite(t *testing.T) {
	srv, asked := liveSite(t)
	dir := site(t, map[string]string{
		"index.html": `<a href="` + srv.URL + `/f.json">f</a>`,
		"f.json":     `{}`,
	})
	code, _, _ := links("-attempts", "1", "-site", "https://example.invalid/", dir)
	if code != 1 || len(asked()) != 1 {
		t.Fatalf("exit %d asked %v", code, asked())
	}
}

// A URL is mapped to dir/<url minus base>; with no base, or another base, the
// whole URL would be taken as a path ("https:/host/x.json" under dir), so a
// file at that odd path must NOT make the URL good.
func TestBuiltFileRefusesWhatIsNotUnderTheBase(t *testing.T) {
	dir := t.TempDir()
	odd := filepath.Join(dir, "https:", "b", "x.json")
	if err := os.MkdirAll(filepath.Dir(odd), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(odd, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if builtFile(dir, "", "https://b/x.json") {
		t.Error("no -site: an URL must not be looked up in the build")
	}
	if builtFile(dir, "https://a/", "https://b/x.json") {
		t.Error("an URL of another host must not be looked up in the build")
	}
}
