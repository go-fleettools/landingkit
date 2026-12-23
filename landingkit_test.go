package landingkit

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The embedded sheet is the file Hugo mounts, not a copy of it.
func TestStylesIsThePartial(t *testing.T) {
	b, err := os.ReadFile("layouts/partials/styles.html")
	if err != nil {
		t.Fatal(err)
	}
	if Styles != string(b) {
		t.Fatal("Styles differs from layouts/partials/styles.html")
	}
	if len(Styles) == 0 {
		t.Fatal("Styles is empty")
	}
}

// No partial ends with a newline. A partial is pasted where it is called, and
// its final newline comes with it: icons/github.html had one and put a
// whitespace text node between the <svg> and the button text, so a landing's
// built page differed by a byte from the copy it replaced, which had none
// (icons/book.html never had one). Harmless inside .btn, an inline-flex with a
// gap, but a byte-for-byte comparison of two builds is how a migration is
// proved, so the rule is stated once, for every partial, and checked here.
func TestNoPartialEndsWithANewline(t *testing.T) {
	var seen int
	err := filepath.WalkDir("layouts/partials", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		seen++
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(string(b), "\n") {
			t.Errorf("%s ends with a newline", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// ⛔ A walk that found nothing would pass every assertion above.
	if seen < 7 {
		t.Fatalf("found %d partials, want the 7 the kit ships", seen)
	}
}

// ⛔ THE MENU IS OPT-IN AND THE BAND IS OPT-OUT, AND THAT IS NOT AN ASYMMETRY
// BY ACCIDENT. A landing that sets no [[params.siblings]] must render the page
// and the stylesheet it rendered before the menu existed: which sites are its
// siblings is nobody's business but its own, and a default list is unthinkable.
// The Digital Commons band is the other way round — since v0.28.0 it is on for
// every landing, because what it names is true of all of them, and a landing
// says no with [params.commons] url = "".
//
// ⚠ The band shipped opt-in in v0.23.0 on a misreading, corrected by the user:
// what belongs to one organisation is the MENU's list, not the band.
func TestTheNewPartialsAreOptIn(t *testing.T) {
	// The ribbon writes nothing when the url is empty, and the menu falls back to
	// the exact anchor the layouts used to write by hand.
	contract(t, "layouts/partials/commons-ribbon.html", []string{
		`{{- $url := partial "commons-url.html" . }}`, // ONE answer, shared with the sheet
		`{{- with $url }}`, // nothing at all when it is empty
		`class="commons-ribbon"`,
		`{{ i18n "kit_digitalCommons" | safeHTML }}`,
	})
	// ⛔⛔ `isset`, NOT a `default` PIPELINE, AND THAT IS THE WHOLE OPT-OUT.
	// `default` treats "" as absent, so a landing writing url = "" to refuse the
	// band would be handed it anyway. Mutating this line to
	// `{{ $url = .url | default $url }}` leaves the Go suite green and fails the
	// hugo lane's `off` case, which is why that case exists and reads the BUILT
	// page rather than this file.
	contract(t, "layouts/partials/commons-url.html", []string{
		`{{- $url := "https://en.wikipedia.org/wiki/Digital_commons" -}}`,
		`{{ if isset . "url" }}{{ $url = .url }}{{ end }}`,
		`{{- return $url -}}`,
	})
	contract(t, "layouts/partials/brand-menu.html", []string{
		`{{- if $sibs -}}`,
		`<a class="brand" href="/">{{ $mark }}{{ $ctx.Site.Title }}</a>`,
		`<details class="brand-menu">`,
		`{{ i18n "kit_siblingSites" | safeHTML }}`,
	})

	// ⛔⛔ AND IT MUST BE ABLE TO CARRY THE BAR'S LOGO. v0.23.0 shipped this
	// partial writing the title and nothing else, because the example's bar is
	// a bare title and that looked finished. The first real landing to adopt it
	// has an <img class="glyph"> in front of the name, and adopting the menu
	// would have dropped the logo off its top bar.
	//
	// The sheet has styled `.glyph` since the beginning while every landing
	// wrote the <img> by hand: the gap was between what the kit styles and what
	// any partial of it could emit.
	contract(t, "layouts/partials/brand-menu.html", []string{
		`{{- if reflect.IsMap . }}`, // a page context still works: v0.23.0's callers
		`class=\"glyph\" src=\"%s\" width=\"32\" height=\"32\"`,
		`($glyphAlt | htmlEscape)`, // the alt text is a site's, so it is escaped
	})
	g := contract(t, "layouts/partials/styles.html", []string{`.glyph{width:32px;height:32px;`})
	// ⚠ THE PARTIAL'S 32 IS THE SHEET'S 32. Written in two places, they can
	// drift; the attributes exist so the bar does not reflow while the logo
	// loads, and a width that disagreed with the rule would do exactly that.
	if !strings.Contains(g, "width:32px;height:32px") {
		t.Error("the sheet no longer sizes .glyph at 32px: brand-menu.html still writes 32")
	}

	// ⛔ AND THE SHEET'S RULES ARE GUARDED BY THE SAME ANSWER THE MARKUP USES.
	// The menu's rule is guarded on the landing's own param; the band's is
	// guarded on commons-url.html, the partial commons-ribbon.html emits from,
	// so a sheet carrying .commons-ribbon beside a page carrying no band is
	// unreachable. `landingkit verify` compares the <style> block as text, so a
	// landing that opts out has to get its old sheet back exactly.
	s := contract(t, "layouts/partials/styles.html", []string{
		`{{- with partial "commons-url.html" . }}`,
		`.commons-ribbon{position:absolute;top:0;right:0;`,
		`{{- with .Site.Params.siblings }}`,
		`.brand-menu{position:relative}`,
	})
	// Each guarded block must CLOSE before the mantra's, or the mantra would
	// be emitted only for a site that set these params.
	for _, rule := range []string{".commons-ribbon{", ".brand-menu{", ".brand-caret{"} {
		i := strings.Index(s, rule)
		if i < 0 {
			t.Fatalf("%s is not in the sheet", rule)
		}
		if !strings.Contains(s[:i], "{{- with ") {
			t.Errorf("%s is emitted with no `with` guard before it", rule)
		}
	}
	// ⛔ The second band is PARALLEL to the first: same corner, same rotation.
	// A different angle is the one thing that would make them read as two
	// unrelated decorations, and it is a single character to get wrong.
	// ⚠ A TRIPWIRE, NOT A RULE. The second band is placed relative to this one,
	// so a change here silently changes the pair; the literal makes that
	// deliberate rather than accidental. It has already fired once, when the
	// fork band was moved toward the corner on purpose (-36 -> -46), and the
	// computed pair check below is what actually governs the distance.
	if !strings.Contains(s, ".fork-ribbon a{position:absolute;top:48px;right:-52px;") {
		t.Error("the fork band's geometry moved: the second band is placed against it, " +
			"so check assertTheBandsReadAsAPair still passes and update this literal")
	}
	assertTheBandsReadAsAPair(t, s)
	if strings.Count(s, "transform:rotate(45deg)") != 2 {
		t.Errorf("the two bands do not both rotate 45deg: %d occurrence(s)",
			strings.Count(s, "transform:rotate(45deg)"))
	}
	assertTheBandIsClipped(t, s)
}

// ⛔ "LE BANDEAU DIGITAL COMMONS EST TROP BAS" — v0.24.x put 83px of empty page
// between the two bands, which is not a pair, it is two decorations that happen
// to share a corner.
//
// ⚠ AND THE GAP IS NOT THE DIFFERENCE OF THEIR `top` VALUES. Each band rotates
// about its OWN centre, the boxes are different sizes, and each is offset past
// its own right edge. What separates them is the distance from the page's
// top-right corner along the normal to a 45° line:
//
//	cx = W + rightOffset - width/2   (the BOX size drops out entirely)
//	cy = top + height/2
//	d  = (W - cx + cy) / √2
//
// fork 89.8px, band 130.1px, so 40px between centres and, with a 30px band,
// about 10px of page between them.
//
// The bound is generous on purpose: this refuses "clear across the corner",
// not a few pixels of taste.
func assertTheBandsReadAsAPair(t *testing.T, sheet string) {
	t.Helper()
	const bandH = 30
	dist := func(sel, what string) float64 {
		re := regexp.MustCompile(sel + ` a\{position:absolute;top:(\d+)px;right:-(\d+)px;width:(\d+)px`)
		m := re.FindStringSubmatch(sheet)
		if m == nil {
			t.Fatalf("the sheet does not state the %s band's geometry", what)
		}
		var top, right, width float64
		for i, p := range []*float64{&top, &right, &width} {
			v, err := strconv.ParseFloat(m[i+1], 64)
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
			*p = v
		}
		// W cancels: (W - (W + right - width/2) + top + bandH/2) / √2
		return (width/2 - right + top + bandH/2) / math.Sqrt2
	}
	fork := dist(`\.fork-ribbon`, "fork")
	commons := dist(`\.commons-ribbon`, "Digital Commons")
	gap := commons - fork - bandH
	if gap < 0 {
		t.Errorf("the bands overlap: fork %.1fpx from the corner, the second %.1fpx",
			fork, commons)
	}
	if gap > 40 {
		t.Errorf("the second band sits %.0fpx of empty page clear of the fork one "+
			"(fork %.1f, band %.1f from the corner): they read as two decorations, "+
			"not as a pair", gap, fork, commons)
	}
}

// ⛔⛔ A CORNER RIBBON IS ONLY A RIBBON BECAUSE THE BOX CLIPS IT, and v0.23.0's
// second band was too short to reach the edge: BOTH ITS ENDS STOPPED IN
// MID-AIR, which reads as a floating label rather than a band. It was 260px.
//
// `transform:rotate` turns the element about its CENTRE, so a horizontal band
// of length L reaches only L/2·cos45 ≈ 0.354·L each way — measured before it
// turns, which is the trap. With the centre 136px from the box's left edge,
// 260px reached 92px and fell 44px short.
//
// ⛔⛔ AND IT CHECKS BOTH ENDS SINCE v0.25.0, BECAUSE FIXING THE OTHER COMPLAINT
// RE-MADE THIS ONE. The band was moved UP to sit beside the fork band instead
// of 83px clear of it, and that pulled its lower end back INSIDE the box it had
// been leaving. The first version of this test looked only at the left end and
// would have passed. The box shrank to 165 in the same change, which is what
// makes the lower end leave through the BOTTOM edge.
//
// ⚠ IT IS COMPUTED FROM THE SHEET'S OWN NUMBERS, never compared with a
// literal. A test asserting 340 would pass for a box resized under it, which is
// exactly the drift this guards. The band's HEIGHT is the one number taken on
// trust: 7px of padding each side around a 13px line is about 30px, and the
// assertion has 10px of margin for it.
func assertTheBandIsClipped(t *testing.T, sheet string) {
	t.Helper()
	num := func(re, what string) float64 {
		m := regexp.MustCompile(re).FindStringSubmatch(sheet)
		if m == nil {
			t.Fatalf("the sheet does not state the band's %s (%s)", what, re)
		}
		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		return v
	}
	boxW := num(`\.commons-ribbon\{position:absolute;top:0;right:0;width:(\d+)px`, "box width")
	bandW := num(`\.commons-ribbon a\{position:absolute;top:(?:\d+)px;right:-\d+px;width:(\d+)px`, "band width")
	rightOff := num(`\.commons-ribbon a\{position:absolute;top:\d+px;right:-(\d+)px`, "right offset")
	top := num(`\.commons-ribbon a\{position:absolute;top:(\d+)px`, "top")

	const bandH = 30 // 7px padding either side of a 13px line

	// the band's centre, in box coordinates: its right edge sits rightOff past
	// the box's right edge, and rotation is about that centre
	centreX := boxW + rightOff - bandW/2
	centreY := top + bandH/2
	reach := bandW / 2 * math.Cos(math.Pi/4)

	// ⛔ THE UPPER END leaves through the box's left or top edge.
	if x, y := centreX-reach, centreY-reach; x >= 0 && y >= 0 {
		t.Errorf("the band's upper end stops inside the box at (%.0f, %.0f) "+
			"(box %.0f, band %.0f, top %.0f, right -%.0f): it must be clipped by an "+
			"edge, not float",
			x, y, boxW, bandW, top, rightOff)
	}
	// ⛔⛔ AND IT LEAVES THE PAGE AT THE TOP AND AT THE RIGHT, not just anywhere.
	// The box is anchored at the page's top-right corner, so its top and right
	// edges ARE the page's and the other two are mid-page. A band clipped on the
	// left or the bottom stops in the middle of the page, which is the thing a
	// reader asked to be rid of — and "clipped somewhere", which the two checks
	// below test, is satisfied by exactly that.
	if x, y := centreX-reach, centreY-reach; !(y < 0 && x >= 0) {
		t.Errorf("the band's upper end leaves at (%.0f, %.0f): it must cross the "+
			"box's TOP edge (y<0) while still inside it horizontally (x>=0), or it "+
			"stops in the middle of the page instead of running off the top", x, y)
	}
	if x, y := centreX+reach, centreY+reach; !(x > boxW && y <= boxW) {
		t.Errorf("the band's lower end leaves at (%.0f, %.0f), box %.0f: it must "+
			"cross the RIGHT edge (x>box) while still inside vertically (y<=box)",
			x, y, boxW)
	}

	// ⛔ AND THE LOWER END through the right or bottom edge. Moving the band up
	// to pair it with the fork one pulled this end back inside a box that had
	// been big enough; a test that watched only the other end would have passed.
	if x, y := centreX+reach, centreY+reach; x <= boxW && y <= boxW {
		t.Errorf("the band's lower end stops inside the box at (%.0f, %.0f), box %.0f: "+
			"it must be clipped by an edge. A box of at most %.0f px would clip it.",
			x, y, boxW, y-1)
	}

	// ⛔⛔ AND THE BOX MUST HOLD THE WORDS, which is the constraint that was
	// missing when the first attempt at pairing the bands shrank the box: the
	// ends clipped, both assertions above passed, and the band read
	// "gital Commons".
	//
	// The text is centred on the band, so it occupies the centre ±(half its
	// width)·cos45 in BOTH axes. "Digital Commons" is about 110px at 13px bold.
	const textReach = 110 / 2 * 0.7071
	for _, c := range []struct {
		x, y float64
		what string
	}{
		{centreX - textReach, centreY - textReach, "first letters"},
		{centreX + textReach, centreY + textReach, "last letters"},
	} {
		if c.x < 0 || c.y < 0 || c.x > boxW || c.y > boxW {
			t.Errorf("the band's %s fall outside the %0.f px box at (%.0f, %.0f): "+
				"the words are cut off. The box clips the BAND on purpose and the "+
				"TEXT never.", c.what, boxW, c.x, c.y)
		}
	}
}

// contract checks that a partial still says what its README promises.
func contract(t *testing.T, file string, wants []string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	p := string(b)
	for _, want := range wants {
		if !strings.Contains(p, want) {
			t.Errorf("%s lacks %q", file, want)
		}
	}
	return p
}

// The loading carousel keeps its contract: the WAI-ARIA APG carousel
// pattern, no rotation under reduced motion, shown only while the large
// download is still going (a cached load never sees it), and the page's
// API. Its behaviour is driven in Chrome by the playgrounds that use it
// (go-slides.github.io's browsertest/tour.cjs).
func TestLoadingCarousel(t *testing.T) {
	p := contract(t, "layouts/partials/loading-carousel.html", []string{
		`role="region" aria-roledescription="carousel"`,         // the region
		`aria-roledescription="slide"`,                          // labelled slides
		`aria-label="{{ i18n "kit_stopRotation" | safeHTML }}"`, // the rotation button, first in the region
		`aria-live="off"`, `"polite"`, // live only when stopped
		`aria-label="{{ i18n "kit_chooseSlide" | safeHTML }}"`, // the dots' group
		`aria-disabled`,                  // the current dot stays focusable
		`prefers-reduced-motion: reduce`, // no rotation …
		`prefers-reduced-motion:reduce`,  // … and no animation
		`"focusin"`, `"mouseenter"`,      // focus stops, hover pauses
		`if(st.done||st.downloaded)return;`, // the cached-load skip
		`window.landingkitCarousel=api`,     // the page's API
		`downloaded:function`, `api.done=function(reveal,onWait)`,
		// signal mode: the delay counts from downloading(), never from the
		// script, so a cached module or a slow runtime cannot flash the carousel
		`api.downloading=function(){st.downloading=true;if(SIGNAL)arm();};`, `if(!SIGNAL)arm();`,
		`{{ if $.signal }} data-signal="1"{{ end }}`,
		`loading="lazy"`, `im.loading="eager"`, // nothing fetched unless shown; the next one preloaded
	})
	// The rotation button is the region's first control.
	if strings.Index(p, `class="lk-car-rot"`) > strings.Index(p, `class="lk-car-slides"`) {
		t.Error("the rotation button is not the first element of the region")
	}
}

// The hero carousel keeps its contract. With no cards it is the landing's
// hero-terminal.html and nothing else (CI compares two built pages byte for
// byte); with cards it is an APG carousel whose cards share one grid cell
// (no layout shift), whose later pictures wait in data-src, and which
// neither rotates nor animates under reduced motion. Its behaviour is driven
// in Chrome on go-slides.github.io (browsertest/hero.cjs).
func TestHeroCarousel(t *testing.T) {
	p := contract(t, "layouts/partials/hero-carousel.html", []string{
		"{{- if not $cards -}}\n{{ partial \"hero-terminal.html\" . }}\n{{- else -}}", // no cards: the terminal alone
		`role="region" aria-roledescription="carousel"`,
		`aria-roledescription="slide"`,
		`aria-label="{{ i18n "kit_stopRotation" | safeHTML }}"`,
		`aria-live="off"`, `"polite"`,
		`aria-label="{{ i18n "kit_chooseSlide" | safeHTML }}"`,
		`aria-disabled`,
		`"ArrowLeft"`, `"ArrowRight"`, // keyboard
		`"focusin"`, `"mouseenter"`,
		`prefers-reduced-motion: reduce`, `prefers-reduced-motion:reduce`,
		`grid-area:1/1`,                    // every card in one cell: the hero's size from the first paint
		`data-src`, `fetchpriority="high"`, // later pictures wait; the first may be the LCP
		`addEventListener("load"`, // the next one after the page has loaded
		`aria-hidden="true"`,      // hidden cards are hidden from assistive technology
		// terminal = "name" is hero-terminal-name.html, the name a plain word
		"{{ $term = printf \"hero-terminal-%s.html\" $c.terminal }}",
		"findRE `^[a-z0-9]+(-[a-z0-9]+)*$` $c.terminal",
	})
	if strings.Index(p, `class="hero-car-rot"`) > strings.Index(p, `class="hero-car-slides"`) {
		t.Error("the rotation button is not the first element of the region")
	}
	// The sheet precedes the markup: a page that arrives in pieces must not
	// paint the cards unstyled, stacked, and then collapse them (a shift).
	if st, sec := strings.Index(p, "<style>"), strings.Index(p, "<section"); st < 0 || sec < 0 || st > sec {
		t.Error("the carousel's <style> does not come before its <section>")
	}
}

// The hero's row keeps its contract: the kit's order is written ONCE, in the
// range, and docs comes before try, which comes before the rest; a bad kind or
// a button without words stops the build instead of rendering a wrong row.
func TestCtaRowOrder(t *testing.T) {
	p := contract(t, "layouts/partials/cta.html", []string{
		`range $kind := slice "docs" "try" "github" "link"`, // the order
		`errorf "cta: unknown kind`, `errorf "cta %q: href and label are both required"`,
		`btn btn-primary`, `btn btn-try`, `btn btn-ghost`,
	})
	if strings.Index(p, `btn btn-primary" href`) > strings.Index(p, `btn btn-try" href`) {
		t.Error("cta.html renders the red button before the docs button")
	}
}

// The strip says the licence and CGO_ENABLED=0; nothing else the kit renders
// says them again. Only styles.html (the strip) and mantra-on.html (the
// question it asks) may hold them: a partial that printed them would repeat
// the strip on every page, and one that needs to must ask mantra-on.html.
func TestNothingElseRepeatsTheMantra(t *testing.T) {
	var seen int
	err := filepath.WalkDir("layouts/partials", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		seen++
		base := filepath.Base(path)
		if base == "styles.html" || base == "mantra-on.html" || base == "mantra-items.html" || base == "mantra.html" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, w := range []string{"BSD-3", "BSD 3", "CGO_ENABLED", "cgo", "no cgo"} {
			if strings.Contains(strings.ToLower(string(b)), strings.ToLower(w)) && !strings.Contains(string(b), `partial "mantra-on.html"`) {
				t.Errorf("%s says %q without asking mantra-on.html", path, w)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 8 {
		t.Fatalf("walked %d partials", seen)
	}
}

// The mantra: on by default with the fleet's two values, off by
// [params.mantra] show = false, by a page's `mantra: false`, and on the
// full-viewport playground layout; at most four items (a data licence such
// as `fonts: OFL-1.1` beside the code's), of a plain charset. Since v0.7.0
// the chips are TEXT: mantra.html renders them from theme-toggle.html, which
// every landing calls in its nav bar, and styles.html only styles them. No
// `content:` may carry them again: CSS generated content looked right in a
// screenshot and was not text (wave 3 shipped 28 pages where a text check
// found neither value). CI checks the chips are text nodes of the example's
// page, that four are with four, and that, turned off, nothing is rendered.
func TestMantra(t *testing.T) {
	contract(t, "layouts/partials/mantra-items.html", []string{
		`slice "CGO_ENABLED=0" "LICENSE=BSD-3-Clause"`, // the default is written flag-first too
		`errorf "landingkit: [params.mantra] items holds at most four entries`,
		"findRE `^[A-Za-z0-9_.=:+/, -]{1,40}$`",
		// v0.27.0: the build flag is hoisted to the front whatever the
		// landing wrote, by PREFIX so that CGO_ENABLED=1 is hoisted too.
		// These literals pin the mechanism; the hugo lane pins the RESULT
		// (a config with the flag last renders it first), which is the
		// check that fails if the reordering is wrong rather than absent.
		`hasPrefix . "CGO_ENABLED"`,
		`{{- if $flag }}{{ $items = $flag }}{{ range $rest }}{{ $items = $items | append . }}{{ end }}{{ end -}}`,
		`return $items`,
	})
	contract(t, "layouts/partials/mantra-on.html", []string{
		`isset $mt "show"`,
		`if eq .Params.mantra false`,
		`if eq .Layout "playground"`,
		`partial "mantra-items.html" .`,
		`return (and $show (gt (len $items) 0))`,
	})
	contract(t, "layouts/partials/mantra.html", []string{
		`if partial "mantra-on.html" .`,
		`<div class="mantra" role="note"`,
		`<code class="mantra-chip">{{ . }}</code>`, // text, escaped by Hugo
		`range first 2 $items`, `range after 2 $items`,
	})
	contract(t, "layouts/partials/mantra-goarch.html", []string{
		`isset $mt "goarch"`,
		`errorf "landingkit: [params.mantra] goarch %q is not a GOARCH Go knows`,
		`errorf "landingkit: [params.mantra] goarch %q is listed twice"`,
		`return $arch`,
	})
	contract(t, "layouts/partials/mantra.html", []string{
		`$arch := partial "mantra-goarch.html" .`,
		`{{ if $arch }}<span class="mantra-arch">`, // nothing at all without goarch
		`{{ i18n "kit_goarch" }}`,
		`<code class="mantra-chip mantra-goarch">{{ . }}</code>`,
	})
	contract(t, "layouts/partials/theme-toggle.html", []string{`{{ partial "mantra.html" . }}`})
	s := contract(t, "layouts/partials/styles.html", []string{
		`$show := partial "mantra-on.html" .`, // one answer, shared with the landings
		`.nav{padding-bottom:34px}`,
		`.mantra{position:absolute;top:69px;`,
		`.nav{padding-bottom:{{ add 34 (mul 29 $extra) }}px}`, // a row per data chip on a phone
	})
	if strings.Contains(s, "::before{content:") || strings.Contains(s, "::after{content:") || strings.Contains(s, "jsonify | safeCSS") {
		t.Error("the strip is CSS generated content again: it must be text")
	}
}

// ⭐ THE FORK BAND CARRIES THE GITHUB MARK, AFTER ITS WORDS (v0.38.0). The mark
// is the Octicons one the kit already ships (icons/github.html), never a second
// drawing of it; it sits between the words and the closing </a>, so that
// `text-align:center` centres words and mark together, and it is hidden from
// assistive technology because the anchor's aria-label already names GitHub.
func TestTheForkBandCarriesTheGitHubMarkAfterItsWords(t *testing.T) {
	b, err := os.ReadFile("layouts/partials/fork-ribbon.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	words := strings.Index(s, `{{ i18n "kit_forkMe" | safeHTML }}</a>`)
	if words < 0 {
		// the label also appears in aria-label; the one that ends the anchor is the text
		words = strings.LastIndex(s, `{{ i18n "kit_forkMe" | safeHTML }}`)
	}
	mark := strings.Index(s, `{{ partial "icons/github.html" . }}</a>`)
	if words < 0 || mark < 0 {
		t.Fatalf("the fork band does not call icons/github.html right before </a> (words at %d, mark at %d)", words, mark)
	}
	if mark < words {
		t.Error("the GitHub mark comes BEFORE the words: it belongs to their right")
	}
	g, err := os.ReadFile("layouts/partials/icons/github.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`fill="currentColor"`, `aria-hidden="true"`, "mark-github"} {
		if !strings.Contains(string(g), want) {
			t.Errorf("icons/github.html lost %s", want)
		}
	}
	contract(t, "layouts/partials/styles.html", []string{
		`.fork-ribbon .icon{vertical-align:-3px;margin-left:6px}`,
	})
}

// ⛔ A PHONE: a pill with text and an element child must not be a flex
// container, and the mantra's code chips must not run under the corner band.
// Both were measured in Chromium at 390px on go-compressions.github.io with
// v0.39.2: the pills split into columns (CSS Flexbox 1 §4: each run of text
// and each child of a flex container is its own flex item) and the licence
// chip sat under the Digital Commons band. A test reading the sheet as text
// is the cheap tripwire; the capture is the measurement.
func TestPhoneWidthPillsAndMantra(t *testing.T) {
	b, err := os.ReadFile("layouts/partials/styles.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, ".pill{display:inline-flex;") {
		t.Error("the desktop pill is no longer an inline-flex row")
	}
	if !regexp.MustCompile(`@media\(max-width:600px\)\{\.pill\{display:inline-block;`).MatchString(s) {
		t.Error("below 600px .pill is not an inline-block: text and <strong> split into flex columns")
	}
	if !strings.Contains(s, "overflow-wrap:anywhere") {
		t.Error("a long token in a pill can overflow a phone: overflow-wrap is missing")
	}
	loc := regexp.MustCompile(`@media\(max-width:600px\)\{\s*\.mantra-row\{flex-direction:column;`).FindStringIndex(s)
	if loc == nil {
		t.Fatal("below 600px the code's chips are still one row, under the commons band")
	}
	// The extra row exists for the commons band only (the fork band alone
	// clears the chips), so a landing that refuses the band must not get it:
	// the rule sits in a `with partial "commons-url.html"` block, opened
	// before it and not closed in between.
	// Spelling-independent (text/template, "Text and spaces": a trim marker
	// is `-` plus white space inside the delimiters, optional on either
	// side): read the actions, track block depth from the last `with`.
	if !insideCommonsWith(s[:loc[0]]) {
		t.Error("the phone mantra-row rule is not inside a commons-url.html block: a landing refusing the band gets it")
	}
}

var (
	tplWith = regexp.MustCompile(`^with\s+partial\s+"commons-url\.html"\s+\.$`)
	tplOpen = regexp.MustCompile(`^(if|with|range|block|define)\b`)
	tplElse = regexp.MustCompile(`^else\b`)
)

// tplActions returns the body of each action of src, trim markers removed,
// comments dropped. A `}}` inside a quoted string, raw string or comment does
// not end the action.
func tplActions(src string) []string {
	var out []string
	for {
		i := strings.Index(src, "{{")
		if i < 0 {
			return out
		}
		src = src[i+2:]
		j := 0
		for j < len(src) && !strings.HasPrefix(src[j:], "}}") {
			switch {
			case src[j] == '"':
				for j++; j < len(src) && src[j] != '"'; j++ {
					if src[j] == '\\' {
						j++
					}
				}
			case src[j] == '\'':
				// A rune literal, as text/template's lexChar: a backslash
				// escapes the next byte, so '\'' and '\\' end where they
				// should, and a quote inside it opens nothing.
				for j++; j < len(src) && src[j] != '\''; j++ {
					if src[j] == '\\' {
						j++
					}
				}
			case src[j] == '`':
				for j++; j < len(src) && src[j] != '`'; j++ {
				}
			case strings.HasPrefix(src[j:], "/*"):
				if k := strings.Index(src[j+2:], "*/"); k >= 0 {
					j += k + 3
				} else {
					j = len(src)
				}
			}
			j++
		}
		if j > len(src) {
			j = len(src)
		}
		body := src[:j]
		if j < len(src) {
			src = src[j+2:]
		} else {
			src = ""
		}
		if strings.HasPrefix(body, "-") && len(body) > 1 && strings.ContainsRune(" \t\r\n", rune(body[1])) {
			body = body[1:]
		}
		if n := len(body); n > 1 && body[n-1] == '-' && strings.ContainsRune(" \t\r\n", rune(body[n-2])) {
			body = body[:n-1]
		}
		body = strings.TrimSpace(body)
		if strings.HasPrefix(body, "/*") {
			continue
		}
		out = append(out, body)
	}
}

// insideCommonsWith reports whether, at the end of src, the THEN branch of a
// `with partial "commons-url.html" .` action is still open: the last such
// action is followed by no unmatched `end`, and no `else`, `else if` or
// `else with` at its own depth (the else branch is the refused band), whatever
// the trim markers.
func insideCommonsWith(src string) bool {
	acts := tplActions(src)
	last := -1
	for i, body := range acts {
		if tplWith.MatchString(body) {
			last = i
		}
	}
	if last < 0 {
		return false
	}
	depth := 1
	for _, body := range acts[last+1:] {
		switch {
		case tplOpen.MatchString(body):
			depth++
		case tplElse.MatchString(body):
			if depth == 1 {
				return false
			}
		case body == "end":
			depth--
			if depth == 0 {
				return false
			}
		}
	}
	return true
}

func TestInsideCommonsWith(t *testing.T) {
	const w = `with partial "commons-url.html" .`
	for name, tc := range map[string]struct {
		src  string
		want bool
	}{
		"dashed":           {"{{- " + w + " }}x", true},
		"undashed":         {"{{ " + w + " }}x", true},
		"right trim":       {"{{ " + w + " -}}x", true},
		"closed dashed":    {"{{- " + w + " }}x{{- end }}y", false},
		"closed undashed":  {"{{ " + w + " }}x{{ end }}y", false},
		"closed tight":     {"{{- " + w + " -}}x{{- end -}}y", false},
		"nested closed":    {"{{ " + w + " }}{{ if gt 1 0 }}a{{ end }}b", true},
		"nested then end":  {"{{ " + w + " }}{{ if gt 1 0 }}a{{ end }}{{ end }}", false},
		"absent":           {"{{ if x }}y", false},
		"else":             {"{{ " + w + " }}a{{ else }}RULE", false},
		"else dashed":      {"{{- " + w + " }}a{{- else -}}RULE", false},
		"else with":        {"{{ " + w + " }}a{{ else with .X }}RULE", false},
		"else if":          {"{{ " + w + " }}a{{- else if .X }}RULE", false},
		"nested else":      {"{{ " + w + " }}{{ if .X }}a{{ else }}b{{ end }}RULE", true},
		"comment":          {"{{ " + w + " }}{{/* {{ end }} */}}x", true},
		"comment trimmed":  {"{{ " + w + " }}{{- /* end */ -}}x", true},
		"string with }}":   {"{{ " + w + " }}{{ printf \"}}{{ end }}\" }}x", true},
		"raw string":       {"{{ " + w + " }}{{ printf `}} end` }}x", true},
		"char dquote":      {"{{ " + w + " }}{{ if eq .C '\"' }}x{{ end }}{{ end }}", false},
		"char dquote else": {"{{ " + w + " }}{{ if eq .C '\"' }}x{{ end }}{{ else }}RULE", false},
		"char squote":      {"{{ " + w + " }}{{ if eq .C '\\'' }}x{{ end }}y", true},
		"char backslash":   {"{{ " + w + " }}{{ if eq .C '\\\\' }}x{{ end }}{{ else }}RULE", false},
		"char squote else": {"{{ " + w + " }}{{ if eq .C '\\'' }}x{{ end }}{{ else }}RULE", false},
		"minus number":     {"{{-3}}" + "{{ " + w + " }}", true},
	} {
		if got := insideCommonsWith(tc.src); got != tc.want {
			t.Errorf("%s: got %v want %v", name, got, tc.want)
		}
	}
}
