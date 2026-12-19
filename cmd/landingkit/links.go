package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// `links` is the landing kit's link check (it was workflows/links.yml beside
// kit.py): every http(s) URL in the BUILT site must answer 2xx or 3xx.
//
// ⛔ It reads the built site, not the layouts. The first version grepped
// layouts/ and failed on `https://github.com/go-fileshare/{{ .name }}` -- a
// Hugo template expression, not a URL. Skipping anything with a brace would
// have left the per-repository card links unchecked, which is most of a page.
//
// ⛔ A github.com blob link is probed on the RAW host. github.com answers a
// blob page fetched by a program with 503 most of the time -- 3 attempts out
// of 3 on every Actions run, 7 of 8 locally, with githubstatus green -- so a
// checker that asks github.com goes red on any such link, and a lane that is
// red at random is a lane people learn to ignore. A blob link claims "this
// file exists at this ref", and raw.githubusercontent.com answers exactly
// that: 200 for a file, 404 for a missing one. go-ndarray/docs#30 found and
// fixed it there; this is the same rewrite.

var (
	urlRE  = regexp.MustCompile(`https?://[^)">< \t\n\v\f\r]+`)
	blobRE = regexp.MustCompile(`^([^/]+/[^/]+)/blob/`)
	tailRE = regexp.MustCompile(`[?#].*$`)

	// rawBase is the raw host; the tests point it at a local server.
	rawBase = "https://raw.githubusercontent.com"
	sleep   = time.Sleep
)

// ⛔ A CHECKER THAT DOES NOT SAY WHO IT IS GETS 403 FROM WIKIPEDIA, and a 403
// here reads as "this link is broken" — it is not, the page opens in any
// browser. Go's client sends `Go-http-client/2.0`, and Wikimedia's user-agent
// policy refuses a generic library default outright. go-tex.github.io#255 went
// red on https://en.wikipedia.org/wiki/Digital_commons for exactly this, while
// the same URL answered 200 to curl.
//
// This is the second host that needs handling rather than believing: github.com
// answers a blob page with 503 (see the probe rewrite above). The difference is
// that one lies about availability and this one asks to be told who is calling.
//
// ⚠ IT NAMES THE PROGRAM AND ITS REPOSITORY, AND NOTHING ELSE. Wikimedia asks
// for a way to make contact; a project URL is that, and no person's name,
// address or machine belongs in a header a landing's CI sends to every host it
// links to.
const userAgent = "landingkit-links/1 (+https://github.com/go-fleettools/landingkit)"

// probe is the URL actually fetched for u.
func probe(u string) string {
	rest, ok := strings.CutPrefix(u, "https://github.com/")
	if !ok {
		return u
	}
	// The shell's `case https://github.com/*/*/blob/*`: some "/blob/" with a
	// "/" before it.
	i := strings.Index(rest, "/blob/")
	if i < 0 || !strings.Contains(rest[:i], "/") {
		return u
	}
	return rawBase + "/" + tailRE.ReplaceAllString(blobRE.ReplaceAllString(rest, "$1/"), "")
}

// siteURLs are the distinct URLs in the text files under dir. A file with a
// NUL byte is binary (a wasm, an image) and is skipped, as grep skips it.
func siteURLs(dir string) ([]string, error) {
	set := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(b, 0) >= 0 {
			return err
		}
		for _, m := range urlRE.FindAll(b, -1) {
			u := string(m)
			if strings.HasSuffix(u, ".") || strings.HasSuffix(u, ",") {
				u = u[:len(u)-1]
			}
			set[u] = true
		}
		return nil
	})
	urls := make([]string, 0, len(set))
	for u := range set {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	return urls, err
}

// siteBase is the -site base with a trailing slash, so that "https://o.github.io"
// does not also claim "https://o.github.io.evil.example/".
func siteBase(s string) string {
	if s != "" && !strings.HasSuffix(s, "/") {
		return s + "/"
	}
	return s
}

// ownRest is the path of u under the site's own base (query and fragment
// dropped), and whether u is under it at all. The base is compared WITH its
// trailing slash; the bare origin is the site root.
func ownRest(base, u string) (string, bool) {
	base = siteBase(base)
	if base == "" {
		return "", false
	}
	if u == strings.TrimSuffix(base, "/") {
		return "", true
	}
	rest, ok := strings.CutPrefix(u, base)
	if !ok {
		return "", false
	}
	return tailRE.ReplaceAllString(rest, ""), true
}

// deployedOnly lists the paths (under the -site base) that exist only once the
// site is deployed: they are asked of the live site. A path ending in "/" is a
// prefix.
type deployedOnly []string

func (d *deployedOnly) String() string { return strings.Join(*d, ",") }
func (d *deployedOnly) Set(v string) error {
	raw := strings.TrimPrefix(v, "/")
	// The link is judged decoded (climbs), so the entry is too: %2e/ is "./"
	// and %2f/ is "//". p is the decoded entry; raw is what is stored and
	// matched against links.
	p, err := url.PathUnescape(raw)
	if err != nil {
		return fmt.Errorf("%q is not a valid percent-encoded path: %v", v, err)
	}
	if strings.Trim(p, "/") == "" {
		return errors.New("empty path (\"/\" is the site root, which is never deployed-only)")
	}
	if strings.Contains(p, `\`) {
		return fmt.Errorf("%q holds a backslash: it can never match an own-site path", v)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "." || seg == ".." {
			return fmt.Errorf("%q holds a %q segment: it can never match an own-site path", v, seg)
		}
	}
	*d = append(*d, raw)
	return nil
}

// climbs reports whether an own-site path (percent-decoded) holds a ".."
// segment or a backslash, on every OS: the live site resolves ".." before it
// answers (RFC 3986 §5.2.4), so a prefix match on the raw text proves nothing
// about where the request lands, and "\" is a path separator on Windows.
// Such a path is refused, not cleaned.
func climbs(rest string) bool {
	dec, err := url.PathUnescape(rest)
	if err != nil {
		return true
	}
	if strings.Contains(dec, `\`) {
		return true
	}
	for _, seg := range strings.Split(dec, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

func (d deployedOnly) has(base, u string) bool {
	rest, ok := ownRest(base, u)
	if !ok || climbs(rest) {
		return false
	}
	for _, p := range d {
		if rest == p || strings.HasSuffix(p, "/") && strings.HasPrefix(rest, p) {
			return true
		}
	}
	return false
}

// builtFile reports whether u, a URL under the site's own base (-site), names
// a file that exists in the BUILT directory dir: "<base>x/y.json" is dir/x/y.json,
// and "<base>x/" or "<base>x" is dir/x/index.html (Hugo's pretty URLs).
//
// ⛔ WHY: the check used to ask the LIVE site about its own URLs. A change that
// adds a file (a data file the page fetches, a new page) links to a URL that
// answers 404 until the change deploys, so the check failed on the very pull
// request that adds the target, and the only ways out were to hide the link
// from the checker or to merge red (go-tex.github.io#277). The built directory
// IS what will be served, so a file there makes the link good and a file NOT
// there makes it bad (the live site is never asked: a stale deployed copy of a
// renamed file must not pass). Files that exist only after deployment are named
// with -deployed-only.
//
// A ".." segment is refused; a query or fragment is ignored.
func builtFile(dir, base, u string) bool {
	rest, ok := ownRest(base, u)
	if !ok {
		return false
	}
	if climbs(rest) {
		return false
	}
	// climbs refused every path that does not decode, so the error is nil here.
	rest, _ = url.PathUnescape(rest)
	// ⛔ A path that climbs ("..", also written %2e%2e) names nothing in the
	// build: it is refused, not clamped to the root by path.Clean below, which
	// would turn "/../secret.txt" into "secret.txt" and pass it.
	dirPath := strings.HasSuffix(rest, "/") || rest == ""
	rest = path.Clean("/" + rest)[1:]
	if rest == "" {
		rest = "index.html"
	} else if dirPath {
		rest += "/index.html"
	}
	for _, name := range []string{rest, rest + "/index.html"} {
		if st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil && st.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// status is the HTTP status of one GET, following redirects, or 0 when there
// was no answer at all (curl's 000), and the wait the server asked for in a
// Retry-After header (0 when it gave none).
func status(c *http.Client, u string) (code int, ra time.Duration, had bool) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return 0, 0, false
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.Do(req)
	if err != nil {
		return 0, 0, false
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	h := resp.Header.Get("Retry-After")
	return resp.StatusCode, retryAfter(h, now()), h != ""
}

// now is the clock Retry-After dates are read against; the tests fix it.
var now = time.Now

// retryAfter reads a Retry-After value (RFC 9110 §10.2.3): delay-seconds, or
// an HTTP-date. Anything else, or a date in the past, is no wait at all.
func retryAfter(v string, t time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if n, err := strconv.Atoi(v); err == nil {
		if n < 0 {
			return 0
		}
		return time.Duration(n) * time.Second
	}
	if d, err := http.ParseTime(v); err == nil && d.After(t) {
		return d.Sub(t)
	}
	return 0
}

// rateLimited: the server says "not now", not "no such page". 429 Too Many
// Requests (RFC 6585 §4) always, 503 Service Unavailable only with a
// Retry-After -- a 503 without one is a broken server, and fails as before.
func rateLimited(code int, had bool) bool {
	return code == http.StatusTooManyRequests || code == http.StatusServiceUnavailable && had
}

func cmdLinks(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("links", flag.ContinueOnError)
	fl.SetOutput(stderr)
	attempts := fl.Int("attempts", 3, "tries per URL: one is a flake detector rather than a link checker")
	wait := fl.Duration("wait", 3*time.Second, "pause between tries")
	timeout := fl.Duration("timeout", 25*time.Second, "time allowed per request")
	maxWait := fl.Duration("max-retry-after", 60*time.Second, "the longest Retry-After honoured; a rate-limited link waits at most this long per try")
	site := fl.String("site", "", "the site's own base URL (e.g. https://example.github.io/): a URL under it is decided by <built-site-dir> ALONE (the live site is never asked); a missing file fails, except under a -deployed-only path")
	var deployed deployedOnly
	fl.Var(&deployed, "deployed-only", "with -site: a path under the base (repeatable; a trailing / is a prefix) that exists only once deployed, so it is asked of the live site")
	fl.Usage = func() {
		fmt.Fprint(stderr, "usage: landingkit links [flags] <built-site-dir>\n")
		fl.PrintDefaults()
	}
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fl.NArg() != 1 || *attempts < 1 {
		fl.Usage()
		return 2
	}
	urls, err := siteURLs(fl.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "landingkit:", err)
		return 1
	}
	if len(urls) == 0 {
		fmt.Fprintf(stderr, "landingkit: no links found under %s; did the site build?\n", fl.Arg(0))
		return 1
	}
	fmt.Fprintf(stdout, "checking %d distinct URLs\n", len(urls))
	client := &http.Client{Timeout: *timeout}
	failed, unknown := 0, 0
	for _, u := range urls {
		// img.shields.io renders anything asked of it and proves nothing.
		if strings.Contains(u, "img.shields.io") {
			continue
		}
		if _, own := ownRest(*site, u); own && !deployed.has(*site, u) {
			// ⛔ the BUILT directory alone decides: a stale deployed copy of
			// the file must not make a link to a renamed one pass.
			if builtFile(fl.Arg(0), *site, u) {
				fmt.Fprintf(stdout, "  ok   built %s\n", u)
			} else {
				fmt.Fprintf(stdout, "  FAIL ---  %s  (own-site URL, no such file in the built site)\n", u)
				failed++
			}
			continue
		}
		p, code, limited := probe(u), 0, false
		for try := 1; try <= *attempts; try++ {
			var ra time.Duration
			var had bool
			code, ra, had = status(client, p)
			if code >= 200 && code < 400 {
				limited = false
				break
			}
			limited = rateLimited(code, had)
			if try == *attempts {
				break
			}
			// a rate-limited server is given what it asked for, within a
			// bound, and at least an exponential backoff; anything else
			// the plain pause between tries
			pause := *wait
			if limited {
				pause = *wait << (try - 1)
				if ra > pause {
					pause = ra
				}
				if pause > *maxWait {
					pause = *maxWait
				}
			}
			sleep(pause)
		}
		via := ""
		if p != u {
			via = "  (via " + p + ")"
		}
		switch {
		case code >= 200 && code < 400:
			fmt.Fprintf(stdout, "  ok   %03d  %s%s\n", code, u, via)
		case limited:
			// "not now" is not "not found": the link is unknown, said, and
			// does not fail the check; a 404, a 410 or no answer still do
			fmt.Fprintf(stdout, "  WARN %03d  %s%s  (rate limited after %d tries: unknown, not counted as broken)\n", code, u, via, *attempts)
			unknown++
		default:
			fmt.Fprintf(stdout, "  FAIL %03d  %s%s\n", code, u, via)
			failed++
		}
	}
	if unknown > 0 {
		fmt.Fprintf(stderr, "landingkit: warning: %d link(s) could not be checked: the server rate-limited every try\n", unknown)
	}
	if failed > 0 {
		fmt.Fprintf(stderr, "landingkit: %d link(s) or image(s) do not resolve\n", failed)
		return 1
	}
	return 0
}
