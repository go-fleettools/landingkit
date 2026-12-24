package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// fake stands in for hugo and Chrome. No process is started: the tests of a
// command that runs other commands must never be able to run themselves.
type fake struct {
	html     map[string]string     // site dir -> the index.html "hugo" writes
	bg       map[string]color.RGBA // "site-light" etc. -> the colour "Chrome" paints
	bands    map[string][]band     // "site" etc. -> full-width bands painted over bg
	hugoErr  error
	noIndex  bool
	chromErr error
	noShot   bool
	badShot  bool
	calls    []string

	// The probe. "Chrome" answers --dump-dom by keeping the candidate points
	// the injected script asks about that no band covers -- what probe.js
	// does in a real browser -- unless one of these says otherwise.
	chromeRoom int    // window height minus viewport height, as Chrome's --dump-dom has
	leaky      string // the page whose probe does NOT exclude its bands
	silent     bool   // the probe reports nothing
	stray      bool   // the probe reports a point nobody asked about
	narrow     bool   // the probe's viewport is not shotW wide
	stuck      bool   // the probe's viewport ignores the window size
	keepOnly   int    // >0: the probe keeps only this many points
	shotErr    bool   // the screenshot fails, the probe does not
	lockRef    bool   // the ref's directory turns read-only at the first Chrome run
	locked     string // the directory lockRef made read-only, for the cleanup
	probeLink  string // non-empty: "hugo" also emits landingkit-probe.html as a link to this
	probeHTML  map[string]string
}

// band is a full-width stripe from y0 (included) to y1 (excluded).
type band struct {
	y0, y1 int
	c      color.RGBA
}

func (f *fake) run(name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if name == "fake-chrome" {
		return f.chrome(args)
	}
	if f.hugoErr != nil {
		return []byte("hugo said no"), f.hugoErr
	}
	var src, dst string
	for i, a := range args {
		switch a {
		case "--source":
			src = args[i+1]
		case "--destination":
			dst = args[i+1]
		}
	}
	if f.noIndex {
		return nil, nil
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	if f.probeLink != "" {
		if err := os.Symlink(f.probeLink, filepath.Join(dst, "landingkit-probe.html")); err != nil {
			return nil, err
		}
	}
	return nil, os.WriteFile(filepath.Join(dst, "index.html"), []byte(f.html[src]), 0o644)
}

func (f *fake) chrome(args []string) ([]byte, error) {
	if f.chromErr != nil {
		return []byte("chrome said no"), f.chromErr
	}
	var shot string
	theme, height, dump := "light", 0, false
	for _, a := range args {
		if s, ok := strings.CutPrefix(a, "--screenshot="); ok {
			shot = s
		}
		if s, ok := strings.CutPrefix(a, "--window-size=1280,"); ok {
			height, _ = strconv.Atoi(s)
		}
		if a == "--blink-settings=preferredColorScheme=0" {
			theme = "dark"
		}
		if a == "--dump-dom" {
			dump = true
		}
	}
	page, err := url.Parse(args[len(args)-1])
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(filepath.FromSlash(page.Path))
	name := filepath.Base(dir)
	if f.lockRef {
		f.lockRef = false
		f.locked = filepath.Join(filepath.Dir(dir), "ref")
		if err := os.Chmod(f.locked, 0o555); err != nil {
			return nil, err
		}
	}
	if dump {
		return f.dump(filepath.FromSlash(page.Path), name, height)
	}
	if f.shotErr {
		return []byte("no screenshot today"), errors.New("exit 1")
	}
	if f.noShot {
		return nil, nil
	}
	if f.badShot {
		return nil, os.WriteFile(shot, []byte("not a png"), 0o644)
	}
	img := image.NewRGBA(image.Rect(0, 0, 1280, 2400))
	c := f.bg[name+"-"+theme]
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
	}
	for _, b := range f.bands[name] {
		for y := b.y0; y < b.y1; y++ {
			for x := range 1280 {
				img.SetRGBA(x, y, b.c)
			}
		}
	}
	out, err := os.Create(shot)
	if err != nil {
		return nil, err
	}
	defer out.Close()
	return nil, png.Encode(out, img)
}

var askedPoints = regexp.MustCompile(`window\.__landingkitPoints=\[(.*?)\];`)

// dump plays probe.js: it reads the points the injected script asks about
// and answers, on <html>, with the ones no band covers.
func (f *fake) dump(probePage, name string, height int) ([]byte, error) {
	b, err := os.ReadFile(probePage)
	if err != nil {
		return nil, err
	}
	if f.probeHTML == nil {
		f.probeHTML = map[string]string{}
	}
	f.probeHTML[name] = string(b)
	if f.silent {
		return []byte("<html><body></body></html>"), nil
	}
	w, h := 1280, height-f.chromeRoom
	if f.narrow {
		w = 800
	}
	if f.stuck {
		h = 2313
	}
	m := askedPoints.FindSubmatch(b)
	var keep []string
	for _, p := range strings.Split(strings.Trim(string(m[1]), "[]"), "],[") {
		var x, y int
		fmt.Sscanf(p, "%d,%d", &x, &y)
		covered := false
		for _, bd := range f.bands[name] {
			covered = covered || (y >= bd.y0 && y < bd.y1 && name != f.leaky)
		}
		if !covered && y < h {
			keep = append(keep, fmt.Sprintf("%d,%d", x, y))
		}
	}
	if f.keepOnly > 0 {
		keep = keep[:f.keepOnly]
	}
	if f.stray {
		keep = append(keep, "7,7")
	}
	return fmt.Appendf(nil, "noise on stderr\n<html data-landingkit-viewport=\"%dx%d\" data-landingkit-background=\"%s\"><body></body></html>", w, h, strings.Join(keep, " ")), nil
}

var (
	paper  = color.RGBA{255, 255, 255, 255}
	night  = color.RGBA{0x0b, 0x0e, 0x14, 255}
	mint   = color.RGBA{0xf0, 0xfd, 0xf9, 255}
	sheetA = "<style>\n  :root{ --cyan:#b45309; --grad:linear-gradient(135deg,#b45309,#6e3305); --bg:#ffffff; }\n</style>"
	sheetB = "<style>\n  :root{ --cyan:#0079A8; --grad:linear-gradient(135deg,#0079A8,#054A66); --bg:#ffffff; }\n</style>"
)

// sites makes a branded site and an unbranded reference, as on disk.
func sites(t *testing.T) (site, ref string) {
	t.Helper()
	dir := t.TempDir()
	site, ref = filepath.Join(dir, "site"), filepath.Join(dir, "ref")
	for p, toml := range map[string]string{
		site: "title = 'x'\n[params.brand]\n  base = \"#b45309\"\n  deep = \"#6e3305\"\n[[params.repos]]\n  name = \"#ffffff\"\n",
		ref:  "title = 'ref'\n",
	} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "hugo.toml"), []byte(toml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return site, ref
}

func newFake(site, ref string) *fake {
	return &fake{
		html: map[string]string{site: "<html>" + sheetA + "</html>", ref: "<html>" + sheetB + "</html>"},
		bg: map[string]color.RGBA{
			"site-light": paper, "ref-light": paper,
			"site-dark": night, "ref-dark": night,
		},
		chromeRoom: 87, // measured: 2313 px of viewport for a 2400 px window
	}
}

func verify(t *testing.T, f *fake, args ...string) (int, string, string) {
	t.Helper()
	old := runCmd
	runCmd = f.run
	defer func() { runCmd = old }()
	var out, errb bytes.Buffer
	code := run(append([]string{"verify", "-chrome", "fake-chrome", "-out", filepath.Join(t.TempDir(), "renders")}, args...), &out, &errb)
	return code, out.String(), errb.String()
}

func TestVerifyPasses(t *testing.T) {
	site, ref := sites(t)
	f := newFake(site, ref)
	code, out, errs := verify(t, f, site, ref)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	for _, want := range []string{
		"PASS the <style> block equals",
		"PASS light: 92/92 background pixels identical (#ffffff)",
		"PASS dark: 92/92 background pixels identical (#0b0e14)",
		"(builds and renders in ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	// Two builds, four probes, four renders, the theme forced both ways, and
	// ONE probe again: the first one learns that the --dump-dom window keeps
	// 87 px for browser chrome, and every later one asks for 2487.
	if len(f.calls) != 11 || strings.Count(strings.Join(f.calls, "\n"), "--window-size=1280,2487") != 4 {
		t.Fatalf("%d calls: %q", len(f.calls), f.calls)
	}
	for _, want := range []string{"preferredColorScheme=1", "preferredColorScheme=0 --force-dark-mode"} {
		if !strings.Contains(strings.Join(f.calls, "\n"), want) {
			t.Errorf("no render with %q", want)
		}
	}
}

// The defect the kit exists for: go-fft's emerald surfaces. Text equal,
// background not.
func TestVerifyCatchesATintedBackground(t *testing.T) {
	site, ref := sites(t)
	f := newFake(site, ref)
	f.bg["site-light"] = mint
	code, out, _ := verify(t, f, site, ref)
	if code != 1 || !strings.Contains(out, "FAIL light: 92/92 background pixels differ, e.g. (4, 100) site #f0fdf9 ref #ffffff") ||
		!strings.Contains(out, "PASS dark") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// A capture that did not get the theme it asked for is called wrong, not
// compared.
func TestVerifyRefusesAWrongCapture(t *testing.T) {
	site, ref := sites(t)
	f := newFake(site, ref)
	f.bg["ref-dark"], f.bg["site-dark"] = paper, paper
	code, out, _ := verify(t, f, site, ref)
	if code != 1 || !strings.Contains(out, "FAIL dark: the REFERENCE rendered #ffffff, not a dark page; the capture is wrong") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

func TestVerifyCatchesAStyleDifference(t *testing.T) {
	site, ref := sites(t)
	f := newFake(site, ref)
	long := strings.Repeat("x", 200)
	f.html[site] = "<style>\n  --bg:#f0fdf9;\n  " + long + "\n  same\n  extra\n</style>"
	f.html[ref] = "<style>\n  --bg:#ffffff;\n  " + long + "y\n  same\n</style>"
	code, out, _ := verify(t, f, "-pixels=false", site, ref)
	if code != 1 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	for _, want := range []string{
		"FAIL the <style> blocks differ beyond brand values:",
		"  site: --bg:#f0fdf9;\n  ref:  --bg:#ffffff;",
		"  site: " + long[:120] + "\n",
		"  site has 6 lines, ref 5",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "background pixels") {
		t.Error("-pixels=false rendered anyway")
	}
}

// Masking replaces the longest value first and every value of the site's
// [params.brand], but nothing from another table.
func TestBrandValues(t *testing.T) {
	site, _ := sites(t)
	vals, err := brandValues(site)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(vals, " ")
	for _, want := range []string{"#b45309", "#6e3305", "#0079A8", "rgba(34,204,226,.14)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("%q not masked: %v", want, vals)
		}
	}
	if strings.Contains(joined, "#ffffff") {
		t.Errorf("a value outside [params.brand] is masked: %v", vals)
	}
	for i := 1; i < len(vals); i++ {
		if len(vals[i]) > len(vals[i-1]) {
			t.Fatalf("not longest first: %v", vals)
		}
	}
}

func TestVerifyFailures(t *testing.T) {
	site, ref := sites(t)
	empty := t.TempDir()
	for _, c := range []struct {
		name string
		set  func(*fake)
		args []string
		code int
		says string
	}{
		{"hugo fails", func(f *fake) { f.hugoErr = errors.New("exit 1") }, nil, 1, "hugo said no"},
		{"no index.html", func(f *fake) { f.noIndex = true }, nil, 1, "index.html"},
		{"no style", func(f *fake) { f.html[site] = "<html></html>" }, nil, 1, "has no <style> block"},
		{"no hugo.toml", func(f *fake) { f.html[empty] = sheetA }, []string{empty, ref}, 1, "hugo.toml"},
		{"chrome fails", func(f *fake) { f.chromErr = errors.New("exit 1") }, nil, 1, "chrome said no"},
		{"no screenshot", func(f *fake) { f.noShot = true }, nil, 1, "site-light.png"},
		{"not a png", func(f *fake) { f.badShot = true }, nil, 1, "png"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(site, ref)
			c.set(f)
			args := c.args
			if args == nil {
				args = []string{site, ref}
			}
			code, out, errs := verify(t, f, args...)
			if code != c.code || !strings.Contains(errs, c.says) {
				t.Fatalf("exit %d, want %d and %q\nstdout:\n%s\nstderr:\n%s", code, c.code, c.says, out, errs)
			}
		})
	}
}

func TestVerifyUsage(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"verify", "-h"}, 0},
		{[]string{"verify", "-nope"}, 2},
		{[]string{"verify", "one"}, 2},
		{[]string{"verify", "-hugo", " ", "a", "b"}, 2},
	} {
		var out, errb bytes.Buffer
		if code := run(c.args, &out, &errb); code != c.code || !strings.Contains(errb.String(), "landingkit verify") {
			t.Errorf("%v: exit %d, stderr %q", c.args, code, errb.String())
		}
	}
}

func TestResolveExisting(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	want, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := resolveExisting(filepath.Join(link, "a", "b")); err != nil || got != filepath.Join(want, "a", "b") {
		t.Errorf("missing tail through a link: %s, %v", got, err)
	}
	if got, err := resolveExisting(link); err != nil || got != want {
		t.Errorf("existing link: %s, %v", got, err)
	}
}

// A check that cannot be made refuses: both failure paths of resolveExisting
// must stop verify. Neither -out nor the working directory is in a work tree,
// so an answer of "" (read against the working directory) or of the path
// unchanged would have been taken for "outside" and the build would have run.
func TestVerifyRefusesWhenTheCheckCannotBeMade(t *testing.T) {
	site, ref := sites(t)
	t.Chdir(t.TempDir())
	renders := filepath.Join(t.TempDir(), "renders")

	t.Run("nothing resolves", func(t *testing.T) {
		old := evalSymlinks
		evalSymlinks = func(string) (string, error) { return "", errors.New("unreadable") }
		defer func() { evalSymlinks = old }()
		f := newFake(site, ref)
		code, _, errs := verify(t, f, "-out", renders, site, ref)
		if code != 1 || !strings.Contains(errs, "cannot tell whether") || !strings.Contains(errs, "unreadable") {
			t.Fatalf("exit %d: %s", code, errs)
		}
		if len(f.calls) != 0 {
			t.Fatal("built before refusing")
		}
	})

	t.Run("the walk never reaches the root", func(t *testing.T) {
		oldEval, oldDir := evalSymlinks, parentDir
		evalSymlinks = func(string) (string, error) { return "", errors.New("unreadable") }
		parentDir = func(d string) string { return d + "x" }
		defer func() { evalSymlinks, parentDir = oldEval, oldDir }()
		f := newFake(site, ref)
		code, _, errs := verify(t, f, "-out", renders, site, ref)
		if code != 1 || !strings.Contains(errs, "did not reach the root") {
			t.Fatalf("exit %d: %s", code, errs)
		}
		if len(f.calls) != 0 {
			t.Fatal("built before refusing")
		}
	})
}

// A reused -out whose site entry is a link into a work tree must not be
// written through (security review of #63, F2).
func TestVerifyDoesNotWriteThroughALinkedChild(t *testing.T) {
	for _, child := range []string{"site", "ref", "site-light.png"} {
		t.Run(child, func(t *testing.T) {
			site, ref := sites(t)
			tree := t.TempDir()
			if err := os.Mkdir(filepath.Join(tree, ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			victim := filepath.Join(tree, "victim")
			if err := os.Mkdir(victim, 0o755); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "out")
			if err := os.Mkdir(out, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(victim, filepath.Join(out, child)); err != nil {
				t.Skip("symlinks unavailable:", err)
			}
			code, stdout, errs := verify(t, newFake(site, ref), "-out", out, site, ref)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errs)
			}
			left, err := os.ReadDir(victim)
			if err != nil || len(left) != 0 {
				t.Fatalf("the work tree was written through %s: %v, %v", child, left, err)
			}
			if to, err := os.Readlink(filepath.Join(out, child)); err != nil || to != victim {
				t.Fatalf("the link %s was touched: %q, %v", child, to, err)
			}
			runDirBelow(t, stdout, out)
		})
	}
}

// runDirBelow is the directory verify reported rendering in, which must be a
// new directory directly below parent.
func runDirBelow(t *testing.T, stdout, parent string) string {
	t.Helper()
	_, rest, ok := strings.Cut(stdout, "(builds and renders in ")
	dir, _, ok2 := strings.Cut(rest, ")\n")
	if !ok || !ok2 {
		t.Fatalf("no render directory reported:\n%s", stdout)
	}
	if filepath.Dir(dir) != parent || !strings.HasPrefix(filepath.Base(dir), "landingkit-") {
		t.Fatalf("render directory %s is not a landingkit-* directory directly below %s", dir, parent)
	}
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("render directory %s: %v", dir, err)
	}
	return dir
}

// What -out already holds under the names verify uses is left as it is: it
// may be the user's sources or a clone, and deleting it loses work (security
// review of #63, N1).
func TestVerifyLeavesWhatOutHoldsUntouched(t *testing.T) {
	site, ref := sites(t)
	out := t.TempDir()
	keep := map[string]string{
		filepath.Join("site", "index.md"):     "my sources",
		filepath.Join("ref", ".git", "HEAD"):  "ref: refs/heads/main",
		"site-light.png":                      "not a render",
		filepath.Join("landingkit-x", "keep"): "an earlier run",
	}
	for name, body := range keep {
		p := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, stdout, errs := verify(t, newFake(site, ref), "-out", out, site, ref)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	for name, body := range keep {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(got) != body {
			t.Fatalf("%s was touched: now %d bytes, %v", name, len(got), err)
		}
	}
	run := runDirBelow(t, stdout, out)
	if _, err := os.Stat(filepath.Join(run, "site", "index.html")); err != nil {
		t.Fatalf("the build did not land in the run directory: %v", err)
	}
}

// A run directory that cannot be made stops verify before any build. Going on
// would build into the working directory, so the test runs in a temporary one
// (a mutant that goes on must not write into the repository).
func TestVerifyRefusesWhenTheRunDirectoryCannotBeMade(t *testing.T) {
	site, ref := sites(t)
	t.Chdir(t.TempDir())
	old := mkdirTemp
	mkdirTemp = func(string, string) (string, error) { return "", errors.New("busy") }
	defer func() { mkdirTemp = old }()
	f := newFake(site, ref)
	code, _, errs := verify(t, f, "-out", filepath.Join(t.TempDir(), "out"), site, ref)
	if code != 1 || !strings.Contains(errs, "busy") {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if len(f.calls) != 0 {
		t.Fatal("built before refusing")
	}
}

// The error of making -out is the one reported: going on would report a
// later, misleading failure of an entry below it instead.
func TestVerifyReportsTheOutputDirectoryError(t *testing.T) {
	site, ref := sites(t)
	old := mkdirAll
	mkdirAll = func(string, os.FileMode) error { return errors.New("disk full") }
	defer func() { mkdirAll = old }()
	f := newFake(site, ref)
	code, _, errs := verify(t, f, "-out", filepath.Join(t.TempDir(), "out"), site, ref)
	if code != 1 || !strings.Contains(errs, "disk full") {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if len(f.calls) != 0 {
		t.Fatal("built before refusing")
	}
}

func TestVerifyOutputDirectory(t *testing.T) {
	site, ref := sites(t)

	t.Run("refused inside a work tree", func(t *testing.T) {
		tree := t.TempDir()
		if err := os.Mkdir(filepath.Join(tree, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		f := newFake(site, ref)
		code, _, errs := verify(t, f, "-out", filepath.Join(tree, "a", "b"), site, ref)
		if code != 1 || !strings.Contains(errs, "is inside the git work tree "+tree) {
			t.Fatalf("exit %d: %s", code, errs)
		}
		if len(f.calls) != 0 {
			t.Fatal("built before refusing")
		}
	})

	// The macOS lane covered a working or temp directory reached through a
	// symlink (/var -> /private/var); this is the same shape on Linux.
	t.Run("refused through a symlinked working directory", func(t *testing.T) {
		tree := t.TempDir()
		if err := os.Mkdir(filepath.Join(tree, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		sub := filepath.Join(tree, "sub")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(sub, link); err != nil {
			t.Skip("symlinks unavailable:", err)
		}
		t.Chdir(link)
		f := newFake(site, ref)
		code, _, errs := verify(t, f, "-out", "renders", site, ref)
		if code != 1 || !strings.Contains(errs, "is inside the git work tree") {
			t.Fatalf("exit %d: %s", code, errs)
		}
		if _, err := os.Stat(filepath.Join(sub, "renders")); err == nil {
			t.Fatal("renders created inside the work tree")
		}
		if len(f.calls) != 0 {
			t.Fatal("built before refusing")
		}
	})

	t.Run("cannot be created", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(file, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		code, _, errs := verify(t, newFake(site, ref), "-out", filepath.Join(file, "x"), site, ref)
		if code != 1 || !strings.Contains(errs, "not a directory") {
			t.Fatalf("exit %d: %s", code, errs)
		}
	})

	t.Run("a fresh temporary directory by default", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		old := runCmd
		runCmd = newFake(site, ref).run
		defer func() { runCmd = old }()
		var out, errb bytes.Buffer
		if code := run([]string{"verify", "-pixels=false", site, ref}, &out, &errb); code != 0 {
			t.Fatalf("exit %d: %s", code, errb.String())
		}
		// Directly below TMPDIR: the temporary directory is the run's own,
		// so no second one is made inside it.
		runDirBelow(t, out.String(), tmp)
	})

	t.Run("temporary directory fails", func(t *testing.T) {
		old := mkdirTemp
		mkdirTemp = func(string, string) (string, error) { return "", errors.New("disk full") }
		defer func() { mkdirTemp = old }()
		var out, errb bytes.Buffer
		if code := run([]string{"verify", "-pixels=false", site, ref}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "disk full") {
			t.Fatalf("exit %d: %s", code, errb.String())
		}
	})

	t.Run("no absolute path", func(t *testing.T) {
		old := absPath
		absPath = func(string) (string, error) { return "", errors.New("getwd: gone") }
		defer func() { absPath = old }()
		var out, errb bytes.Buffer
		if code := run([]string{"verify", "-pixels=false", "-out", "rel", site, ref}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "getwd: gone") {
			t.Fatalf("exit %d: %s", code, errb.String())
		}
	})
}

func TestFindChrome(t *testing.T) {
	old := chromeCandidates
	defer func() { chromeCandidates = old }()

	chromeCandidates = []string{"landingkit-no-such-browser"}
	if got := findChrome(); got != "" {
		t.Fatalf("found %q", got)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"verify", "a", "b"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "no Chrome found") {
		t.Fatalf("exit %d: %s", code, errb.String())
	}

	// An executable that exists stands for a browser; it is looked up, never run.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	chromeCandidates = []string{"landingkit-no-such-browser", exe}
	if got := findChrome(); got != exe {
		t.Fatalf("found %q, want %q", got, exe)
	}
}

// The real runner, on a program that does not exist: it must report the
// failure rather than start anything.
func TestRunCmd(t *testing.T) {
	if _, err := runCmd("landingkit-no-such-program"); err == nil {
		t.Fatal("ran a program that does not exist")
	}
}

var bgSoft = color.RGBA{0xf7, 0xf8, 0xfb, 255}

// The false FAIL this probe exists for: go-embedded-ruby's .strip, a tall
// full-width band on --bg-soft, sat where the fixed points used to sample.
// The site has the band, the reference does not, and the backgrounds are the
// same: PASS. The witness shows the old points WOULD have read the band.
func TestVerifyIgnoresATallBandAtTheOldSampleHeight(t *testing.T) {
	site, ref := sites(t)
	f := newFake(site, ref)
	f.html[site] = "<html><body>" + sheetA + "</body></html>"
	f.bands = map[string][]band{"site": {{850, 1350, bgSoft}}}
	code, out, errs := verify(t, f, site, ref)
	if code != 0 || !strings.Contains(out, "PASS light: 72/72 background pixels identical (#ffffff)") {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	// The probe went in before </body>, and asked about the gutters.
	if p := f.probeHTML["site"]; !strings.Contains(p, "window.__landingkitPoints=[[4,100],[1275,100],") || !strings.HasSuffix(p, "</script></body></html>") {
		t.Fatalf("probe page:\n%.300s", p)
	}
	old := [][2]int{{4, 900}, {4, 1200}, {1275, 1000}}
	dir := regexp.MustCompile(`\(builds and renders in (.*)\)`).FindStringSubmatch(out)[1]
	px, err := sample(filepath.Join(dir, "site-light.png"), old)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range px {
		if c != (rgb{0xf7, 0xf8, 0xfb}) {
			t.Fatalf("witness: the old point %v reads %s, not the band", old[i], rgbHex(c))
		}
	}
}

// The band is excluded, the background is not: a tinted page with a band
// still FAILS on every point outside the band.
func TestVerifyBandDoesNotHideATint(t *testing.T) {
	site, ref := sites(t)
	f := newFake(site, ref)
	f.bands = map[string][]band{"site": {{850, 1350, bgSoft}}}
	f.bg["site-light"] = mint
	code, out, _ := verify(t, f, site, ref)
	if code != 1 || !strings.Contains(out, "FAIL light: 72/72 background pixels differ, e.g. (4, 100) site #f0fdf9 ref #ffffff") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

func TestVerifyProbeVerdicts(t *testing.T) {
	site, ref := sites(t)
	for _, c := range []struct {
		name string
		set  func(*fake)
		says string
	}{
		// A page whose gutters are all covered is not passed for lack of
		// evidence.
		{"too little background", func(f *fake) { f.keepOnly = minPoints - 1 },
			"FAIL light: too little page background to judge: 7 points on the site, 7 on the reference, want 8 each"},
		// A probe that let a band through on the REFERENCE is caught by the
		// reference not being one colour.
		{"leaky reference", func(f *fake) {
			f.bands = map[string][]band{"ref": {{850, 1350, bgSoft}}}
			f.leaky = "ref"
		}, "FAIL light: the REFERENCE's background is not one colour: #ffffff at (4, 100), #f7f8fb at (4, 850)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(site, ref)
			c.set(f)
			code, out, _ := verify(t, f, site, ref)
			if code != 1 || !strings.Contains(out, c.says) {
				t.Fatalf("exit %d, want 1 and %q\n%s", code, c.says, out)
			}
		})
	}
}

func TestVerifyProbeFailures(t *testing.T) {
	site, ref := sites(t)
	for _, c := range []struct {
		name string
		set  func(*fake)
		says string
	}{
		{"silent", func(f *fake) { f.silent = true }, "probing site light: the probe did not report"},
		{"stray point", func(f *fake) { f.stray = true }, `probing site light: "7,7" is not a point that was asked about`},
		{"narrow", func(f *fake) { f.narrow = true }, "the probe's viewport is 800x2313, the screenshot's 1280x2400"},
		{"stuck", func(f *fake) { f.stuck = true }, "the probe's viewport is 1280x2313, the screenshot's 1280x2400"},
		{"screenshot fails", func(f *fake) { f.shotErr = true }, "rendering site light: exit 1\nno screenshot today"},
		{"probe page cannot be written", func(f *fake) { f.lockRef = true }, "landingkit-probe.html: permission denied"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(site, ref)
			c.set(f)
			code, out, errs := verify(t, f, site, ref)
			if f.locked != "" {
				defer os.Chmod(f.locked, 0o755)
			}
			if code != 1 || !strings.Contains(errs, c.says) {
				t.Fatalf("exit %d, want 1 and %q\nstdout:\n%s\nstderr:\n%s", code, c.says, out, errs)
			}
		})
	}
}

// The probe reads the built page; a page gone between the build and the
// probe is an error, not an empty probe.
func TestProbeWithoutAPage(t *testing.T) {
	v := verifier{out: t.TempDir(), chrome: "fake-chrome"}
	if _, err := v.probe("site", false); err == nil || !strings.Contains(err.Error(), "index.html") {
		t.Fatalf("err = %v", err)
	}
}

// A build can emit a landingkit-probe.html of its own -- Hugo copies a link
// in a site's static/ as a link -- and the probe page must replace that entry,
// never write through it into what it points at (security re-review of #63,
// N2).
func TestVerifyDoesNotWriteTheProbeThroughALink(t *testing.T) {
	site, ref := sites(t)
	victim := filepath.Join(t.TempDir(), "victim.html")
	if err := os.WriteFile(victim, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := newFake(site, ref)
	f.probeLink = victim
	code, out, errs := verify(t, f, site, ref)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errs)
	}
	if b, err := os.ReadFile(victim); err != nil || string(b) != "mine" {
		t.Fatalf("the link's target was written: now %d bytes, err %v", len(b), err)
	}
}

func TestWriteNew(t *testing.T) {
	d := t.TempDir()
	victim := filepath.Join(d, "victim")
	if err := os.WriteFile(victim, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "page.html")
	if err := os.Symlink(victim, p); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(p, []byte("probe")); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("%s is not a regular file now: %v %v", p, fi, err)
	}
	if b, _ := os.ReadFile(p); string(b) != "probe" {
		t.Fatalf("page holds %q", b)
	}
	if b, _ := os.ReadFile(victim); string(b) != "mine" {
		t.Fatalf("the link's target was written: %q", b)
	}
	// A second write replaces the file the first made (one per theme).
	if err := writeNew(p, []byte("again")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "again" {
		t.Fatalf("page holds %q", b)
	}
	// An entry that cannot be removed is an error, reported as the removal's,
	// not left to O_EXCL.
	full := filepath.Join(d, "full")
	if err := os.MkdirAll(filepath.Join(full, "child"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(full, nil); err == nil || !strings.HasPrefix(err.Error(), "remove ") {
		t.Fatalf("err = %v, want the removal's", err)
	}
}

// A link put at the path between the remove and the create, as a racer would,
// is refused by O_EXCL rather than written through.
func TestWriteNewRefusesARacedLink(t *testing.T) {
	d := t.TempDir()
	victim := filepath.Join(d, "victim")
	if err := os.WriteFile(victim, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { afterRemove = func(string) {} })
	afterRemove = func(p string) {
		if err := os.Symlink(victim, p); err != nil {
			t.Fatal(err)
		}
	}
	err := writeNew(filepath.Join(d, "page.html"), []byte("probe"))
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("err = %v, want the create refused", err)
	}
	if b, _ := os.ReadFile(victim); string(b) != "mine" {
		t.Fatalf("the raced link's target was written: %q", b)
	}
}

// A comment that names the table before it (go-widgets.github.io, 2026-10-11:
// "reads its colours from [params.brand] below") must not be taken for the
// table: the header is found at the start of a line, so the values masked are
// the table's, not none.
func TestBrandValuesHeaderInAComment(t *testing.T) {
	site := t.TempDir()
	toml := "title = \"x\"\n# The sheet reads its colours from [params.brand] below.\n[params.brand]\n  base = \"#0d9488\"\n  deep = \"#085a53\"\n\n[[params.modules]]\n  name = \"a\"\n"
	if err := os.WriteFile(filepath.Join(site, "hugo.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	vals, err := brandValues(site)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(vals, " ")
	for _, want := range []string{"#0d9488", "#085a53"} {
		if !strings.Contains(joined, want) {
			t.Errorf("%q not masked: %v", want, vals)
		}
	}
}
