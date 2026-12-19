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

// A mistyped path and a directory without an index are NOT built files: they
// fail, and the live site is not asked.
func TestOwnSiteURLNotBuiltFails(t *testing.T) {
	srv, asked := liveSite(t)
	dir := site(t, map[string]string{
		"index.html":                    `<a href="` + srv.URL + `/playground/announcement.json">typo</a> <a href="` + srv.URL + `/empty/">e</a>`,
		"playground/announcements.json": `{}`,
		"empty/other.txt":               `x`,
	})
	code, out, errs := links("-attempts", "1", "-site", srv.URL+"/", dir)
	if code != 1 || strings.Count(out, "  FAIL ---") != 2 || !strings.Contains(errs, "2 link(s) or image(s) do not resolve") {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	if len(asked()) != 0 {
		t.Fatalf("asked %v", asked())
	}
}

// The reviewer's repro: the DEPLOYED site still serves /old.json (200), the
// build holds only new.json, and the page links to old.json. It must fail.
func TestStaleDeployedCopyDoesNotPass(t *testing.T) {
	sleepOld := sleep
	sleep = func(time.Duration) {}
	defer func() { sleep = sleepOld }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old.json" {
			w.Write([]byte("{}"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	dir := site(t, map[string]string{
		"index.html": `<a href="` + srv.URL + `/old.json">old</a>`,
		"new.json":   `{}`,
	})
	code, out, errs := links("-attempts", "1", "-site", srv.URL+"/", dir)
	if code == 0 || !strings.Contains(out, "FAIL") {
		t.Fatalf("a stale deployed file passed: exit %d\n%s%s", code, out, errs)
	}
}

// -deployed-only names what exists only after deployment: asked of the live
// site, exact path or "dir/" prefix.
func TestDeployedOnlyIsAskedLive(t *testing.T) {
	srv, asked := liveSite(t)
	dir := site(t, map[string]string{
		"index.html": `<a href="` + srv.URL + `/gen/a.json">a</a> <a href="` + srv.URL + `/b.json">b</a>`,
	})
	code, out, _ := links("-attempts", "1", "-site", srv.URL+"/", "-deployed-only", "/gen/", "-deployed-only", "b.json", dir)
	if code != 1 || len(asked()) != 2 || strings.Count(out, "FAIL 404") != 2 {
		t.Fatalf("exit %d asked %v\n%s", code, asked(), out)
	}
	if code, _, errs := links("-site", srv.URL+"/", "-deployed-only", "", "x"); code != 2 {
		t.Fatalf("empty -deployed-only: exit %d %s", code, errs)
	}
}

// A path that climbs out of the build, plain or percent-encoded, is refused
// even when the file it would reach exists. path.Clean alone would clamp
// "/../secret.txt" to "secret.txt" and pass it.
func TestOwnSiteTraversalIsRefused(t *testing.T) {
	dir := site(t, map[string]string{
		"index.html": `x`,
		"secret.txt": `s`,
		"a/b.txt":    `s`,
	})
	const base = "https://o.example/"
	for _, u := range []string{base + "../secret.txt", base + "%2e%2e/secret.txt", base + "%2E%2E/secret.txt", base + "a/../../secret.txt", base + "a/%2e%2e/%2e%2e/secret.txt"} {
		if builtFile(dir, base, u) {
			t.Errorf("%s passed", u)
		}
	}
	if !builtFile(dir, base, base+"a/b.txt") || !builtFile(dir, base, base+"./secret.txt") {
		t.Error("a plain path no longer passes")
	}
}

// A malformed percent-escape names nothing (it must not decay to the root
// page), and the allow-list never claims a URL of another host.
func TestMalformedEscapeAndForeignHostAreRefused(t *testing.T) {
	dir := site(t, map[string]string{"index.html": `x`})
	if builtFile(dir, "https://o.example/", "https://o.example/%zz") {
		t.Error("a malformed escape passed as the root page")
	}
	if (deployedOnly{""}).has("https://o.example/", "https://other.example/x") {
		t.Error("the allow-list claimed a URL of another host")
	}
}

// The base is compared with its trailing slash: a host that merely starts with
// the site's is not the site.
func TestSiteBaseIsNormalised(t *testing.T) {
	dir := site(t, map[string]string{"index.html": `x`, "f.json": `{}`, ".evil.example/f.json": `{}`})
	if !builtFile(dir, "https://o.github.io", "https://o.github.io/f.json") || !builtFile(dir, "https://o.github.io", "https://o.github.io") {
		t.Error("a base without a slash must still claim its own URLs")
	}
	if builtFile(dir, "https://o.github.io", "https://o.github.io.evil.example/f.json") {
		t.Error("a look-alike host passed as the site")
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

// The follow-up of the review of #57: with -deployed-only gen/, the link
// "gen/../old.json" matches the prefix but the live site resolves it to
// /old.json, where a stale deployed copy answers 200. It must fail, and the
// live site must not be asked.
func TestDeployedOnlyPrefixDoesNotLaunderDotDot(t *testing.T) {
	sleepOld := sleep
	sleep = func(time.Duration) {}
	defer func() { sleep = sleepOld }()
	var asked []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/old.json" {
			w.Write([]byte("{}"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	for _, p := range []string{"gen/../old.json", "gen/%2e%2e/old.json", "gen/%2E%2E/old.json", "gen/..%2fold.json"} {
		mu.Lock()
		asked = nil
		mu.Unlock()
		dir := site(t, map[string]string{
			"index.html": `<a href="` + srv.URL + `/` + p + `">old</a>`,
			"new.json":   `{}`,
		})
		code, out, errs := links("-attempts", "1", "-site", srv.URL+"/", "-deployed-only", "gen/", dir)
		if code == 0 || !strings.Contains(out, "FAIL") {
			t.Errorf("%s: a stale deployed file passed: exit %d\n%s%s", p, code, out, errs)
		}
		mu.Lock()
		n := len(asked)
		mu.Unlock()
		if n != 0 {
			t.Errorf("%s: the live site was asked %v", p, asked)
		}
	}
}

// "-deployed-only /" is an empty entry that can only be a mistake.
func TestDeployedOnlyRootIsRefused(t *testing.T) {
	for _, v := range []string{"/", "//"} {
		code, _, errs := links("-site", "https://o.example/", "-deployed-only", v, "x")
		if code != 2 || !strings.Contains(errs, "deployed-only") {
			t.Errorf("-deployed-only %q: exit %d %s", v, code, errs)
		}
	}
}

// A backslash in an own-site path is refused on every OS: where it is a path
// separator, "..\secret.txt" would climb out of the build directory.
func TestOwnSiteBackslashIsRefused(t *testing.T) {
	dir := site(t, map[string]string{"index.html": `x`, "secret.txt": `s`, "a/b.txt": `s`})
	const base = "https://o.example/"
	for _, u := range []string{base + `..\secret.txt`, base + `a\..\secret.txt`, base + `a%5Cb.txt`, base + `a%5c..%5csecret.txt`, base + `a\b.txt`, base + `a/..\secret.txt`, base + `a/%5c..%5csecret.txt`} {
		if builtFile(dir, base, u) {
			t.Errorf("%s passed", u)
		}
		if (deployedOnly{"a/"}).has(base, u) {
			t.Errorf("%s matched -deployed-only", u)
		}
	}
}

// A malformed escape under a -deployed-only prefix is not asked of the live
// site either: the server could read it as anything.
func TestDeployedOnlyRefusesMalformedEscape(t *testing.T) {
	if (deployedOnly{"gen/"}).has("https://o.example/", "https://o.example/gen/%zz") {
		t.Error("a malformed escape matched -deployed-only")
	}
	if !(deployedOnly{"gen/"}).has("https://o.example/", "https://o.example/gen/a%20b.json") {
		t.Error("a well-formed path no longer matches -deployed-only")
	}
}

// An entry with a "." or ".." segment or a backslash can never match a link
// legitimately (and "./old.json" is answered by most servers from the root):
// it is refused at flag parsing.
func TestDeployedOnlyRefusesDotAndBackslashEntries(t *testing.T) {
	for _, v := range []string{".", "./", "/.", "./old.json", "gen/./a", "gen/../a", "..", `gen\a`, `\`,
		"%2e/", "%2E/", "gen/%2e/", "%2e%2e/", "gen/%2E%2E/a", "gen%5c", "gen%5Ca", "gen%2f..%2fa", "%zz", "%2f", "%2F", "%2f/", "%2F%2f"} {
		code, _, errs := links("-site", "https://o.example/", "-deployed-only", v, "x")
		if code != 2 || !strings.Contains(errs, "deployed-only") {
			t.Errorf("-deployed-only %q: exit %d %s", v, code, errs)
		}
	}
	// A malformed escape is refused as such, not as an empty path.
	if _, _, errs := links("-site", "https://o.example/", "-deployed-only", "%zz", "x"); !strings.Contains(errs, "percent-encoded") {
		t.Errorf("malformed escape: %s", errs)
	}
	var d deployedOnly
	if err := d.Set("gen/a.json"); err != nil {
		t.Errorf("a plain entry refused: %v", err)
	}
}
