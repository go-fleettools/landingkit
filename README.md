# landingkit

The go-* landing pages' shared design, as a **Hugo module**, and the command
that derives a landing's brand from its logo and checks a landing against the
reference.

Taken from **go-fileshare.github.io**, the reference. A landing that uses this
kit renders go-fileshare's page with its own logo and its own accent colour,
and nothing else differs.

Before this repository existed, every landing **copied** the partials, and the
copies drifted: six landings carry a variant `styles.html` today. A landing
that imports the module cannot drift; it can only fall behind a version, and
Renovate proposes the bump.

| path | role |
|:--|:--|
| `layouts/partials/styles.html` | the whole design. Brand colours come from `[params.brand]`, defaulting to go-fileshare's cyan. It also emits `<meta name="darkreader-lock">` and the fork ribbon's CSS |
| `layouts/partials/theme-toggle.html` | system / light / dark |
| `layouts/partials/fork-ribbon.html` | the "Fork me on GitHub" corner ribbon, with the GitHub mark (Octicons `mark-github`, MIT, `icons/github.html`) to the right of its words since v0.38.0 — the band moved toward the Digital Commons one to be long enough — and since v0.29.0 the Digital Commons band beside it — the call every landing already makes is the only way that band reaches a layout written before it existed |
| `layouts/partials/commons-ribbon.html` | opt-in: a "Digital Commons" band in the SAME corner, outside the fork one and at the same 45°, so the two are parallel. on for every landing since v0.28.0, pointing at the Wikipedia article; `[params.commons]` `url` points it elsewhere and `url = ""` turns it off, after which neither the band nor its CSS exists and the site is unchanged. It carries the Octicons `law` scales since v0.27.0 — there is no Digital Commons logo to use, the name being Elsevier/RELX's trademark |
| `layouts/partials/brand-menu.html` | opt-in: the top bar's title as a `<details>` menu of the organisation's other sites (v0.23.0; logos v0.24.0), from `[[params.siblings]]` (`name`, `url`), the site's own home first. With no siblings it is the plain `<a class="brand">` the layouts wrote by hand, character for character (v0.23.0) |
| `layouts/partials/icons/github.html` | the GitHub mark (Octicons, MIT: `icons/OCTICONS-LICENSE`) |
| `layouts/partials/icons/browser.html` | a browser window (Octicons "browser", MIT) for "Try it in your browser": `{{ partial "icons/browser.html" . }}` inside the `btn btn-try` link, white on the red like the text (v0.10.0) |
| `layouts/partials/icons/book.html` | an open book (Octicons "book", MIT) for every "Read the documentation" button |
| `layouts/partials/icons/graph.html` | a rising line graph (Octicons "graph", MIT) for a "Benchmarks" button (v0.17.0) |
| `layouts/partials/icons/rocket.html` | a rocket (Octicons "rocket", MIT) for a "Quickstart" or "Get started" button (v0.17.0) |
| `layouts/partials/loading-carousel.html` | optional: a carousel of what a project does, shown while a page loads something large (a WebAssembly playground); `landingkit.LoadingCarousel` renders the same file for a page Hugo does not build (v0.12.0) |
| `layouts/partials/commons-url.html` | where the band points, and whether it is there at all: the default, and `url = ""` as the opt-out. Read by both the band and the stylesheet so they cannot disagree (v0.28.0). It reads Hugo's global `site`, not `.Site`, because `fork-ribbon.html` is called with a string and has no page context |
| `layouts/partials/mantra.html`, `mantra-items.html` | the strip's chips as text (rendered from `theme-toggle.html`), and the checked list of them |
| `layouts/partials/mantra-on.html` | whether the page shows the mantra strip, for a landing's own licence line (shown only without the strip) |
| `layouts/partials/hero-carousel.html` | optional: the hero's terminal as a carousel of cards (picture, terminal, caption); with no cards, the terminal byte for byte; more than one terminal with `terminal = "<name>"` (v0.11.0) |
| `i18n/<lang>.yaml` | the words the partials write (labels, aria-labels, "Read more"…), in English, French, German, Spanish, Italian, Polish, Brazilian Portuguese, Russian, Ukrainian, Simplified Chinese, Korean and Japanese (v0.8.0; Italian to Ukrainian in v0.15.0) |
| `layouts/partials/inline-code-style.html` | opt-in: inline `code` (not `pre`) is one unbreakable unit (an inline-block that wraps inside itself only when wider than the line): a browser breaks after a hyphen, so `---` could end a line as "–" and begin the next as "––"; call it after `styles.html`; a site that does not is unchanged (v0.16.0) |
| `layouts/partials/btn-try-style.html` | opt-in: the red `btn btn-try` button (white text, hover and focus states); a site that does not call it is unchanged (v0.9.0) |
| `layouts/partials/cta.html` | the hero's call-to-action row, rendered from `[[params.cta]]` (`kind` = docs, try, github or link) in the kit's order: docs, try, then the rest (v0.14.0) |
| `layouts/partials/language-selector.html` | the language combo of the top bar; nothing on a site with one language (v0.8.0) |
| `layouts/partials/i18n-head.html`, `i18n-style.html` | the hreflang alternates, and the selector's and the CJK languages' sheet, a second `<style>`; nothing on a site with one language (v0.8.0) |
| `layouts/partials/html-lang.html`, `language-label.html` | a Language's locale (`zh-Hans`) for `lang=`, and its name in its own language (v0.8.0) |
| `cmd/landingkit` | `brand`, `verify` and `links`, below |
| `workflows/links.yml` | a template for a landing's link check, running `landingkit links` at the version the landing pins |
| `example/` | the smallest site importing the module; CI builds it and verifies it |

## Importing it in a landing

The partial names are unchanged, so `{{ partial "styles.html" . }}` keeps
working. A site's own `layouts/partials/<name>` still wins over the module's,
which is how a landing keeps a partial of its own (go-fft's `icons/play.html`)
and how a deliberate override stays possible and visible.

**1. `hugo.toml`**

```toml
[module]
  [[module.imports]]
    path = "github.com/go-fleettools/landingkit"
```

**2. `go.mod`** at the root of the site. Hugo resolves modules with the `go`
command, so the version is pinned here:

```
module github.com/<org>/<org>.github.io

go 1.27.1

require github.com/go-fleettools/landingkit v0.3.0
```

and run `hugo mod get github.com/go-fleettools/landingkit@v0.3.0` to write
`go.sum`. A nested Go module (go-fft's and go-ndarray's `playground/`) is not
affected: it has its own `go.mod`, which makes it a separate module.

**3. `kit.go`** next to it. ⛔ Do not skip this one:

```go
//go:build tools

package site

import _ "github.com/go-fleettools/landingkit"
```

A Hugo site has no Go code, so `go mod tidy` finds nothing that uses the module
and **deletes the requirement** -- measured on `example/`: with this file the
`require` survives tidy, without it the line is gone. The fleet's Renovate
presets set `postUpdateOptions: ["gomodTidy"]`, so every bump would arrive as a
pull request that silently removes the module, and the grouped dependency
branch is auto-merged. The build tag keeps the file out of every build; it
exists only to be seen by tidy. CI checks this on `example/`.

**4. The Pages workflow needs Go.** Add `actions/setup-go` before `hugo` in
every job that builds the site (`go-version-file: go.mod`).

**5. Delete the copied partials** -- `styles.html`, `theme-toggle.html`,
`fork-ribbon.html`, `icons/github.html`, `icons/book.html`,
`icons/OCTICONS-LICENSE` -- and prove the built site is byte-identical before
and after (`hugo` on both commits, `diff -r public-before public-after`).

## How the brand colours are derived

The brand colour is **read from the logo's gradient**, never chosen, and it is
the only thing an organisation sets. Backgrounds, surfaces, greys and borders
belong to the sheet and cannot be configured: go-fft and go-ndarray once grew
`surfaces` parameters that tinted their backgrounds emerald (`#f0fdf9` light,
`#04130d` dark, where the reference is `#ffffff` and `#0b0e14`), and this kit
removes the means to do that.

```
landingkit brand static/img/logo.svg >> hugo.toml   # then remove the old block
```

The first two `stop-color="#rrggbb"` of the SVG are the gradient; the lighter
one (by WCAG relative luminance) is `bright`, the darker one is `base`.

| key | rule |
|:--|:--|
| `base` | the gradient's DARK stop: the brand colour on white, and what every tint below is built from |
| `bright` | the gradient's LIGHT stop: the brand colour in dark mode |
| `deep` | `base` darkened by 39 % |
| `shadow`, `glow`, `wash` | `base` at alpha .7, .6, .10 |
| `washDeep` | `deep` at .06 |
| `chipBg`, `chipBorder` | `bright` mixed into white at 12 % and 30 % |
| `chipFg` | `deep` |
| `chipBgDark`, `chipBorderDark` | `bright` at .14 and .32 |
| `chipFgDark` | `bright` mixed with 45 % white |
| `statsEnd`, `bandText` | `bright` mixed into white at 24 % and 16 %: the stats figures' gradient end and the CTA band's paragraph (v0.3.0) |
| `accent` | `base` moved toward black until it reaches 4.5:1 on white, and not at all if it is already there |
| `accentDark` | `bright` moved toward white until it reaches 4.5:1 on `#0b0e14`, same rule |

The block also records both contrast ratios, so a logo whose dark stop is too
light to carry text on white is visible in the diff that introduces it.

### The accents: a logo is exempt from the contrast rule, the text in its colour is not

`--accent` paints `.eyebrow` (13px, weight 800), `.backlink` (14px, weight 700)
and a benchmark cell. None of them is large-scale text under WCAG 2.2 (18pt, or
14pt bold = 18.66px), so SC 1.4.3 asks the full **4.5:1** -- and the exemption
it grants to "text that is part of a logo or brand name" does not reach text
merely painted in the logo's colour.

Until v0.19.0 the accent *was* the stop, as read. Two brands failed, and the
generator had been printing one of the two numbers all along:

| brand | theme | was | is |
|:--|:--|--:|--:|
| go-widgets teal `#0d9488` | light | **3.74:1** | 4.69:1 |
| the document family's indigo `#4f46e5` | dark | **3.07:1** | 4.61:1 |

So the accent is the stop **moved only as far as the bar asks**, in steps of
4 % -- the same step `statsEnd` and `bandText` use, for the same reason: a
channel is `(c·(25−k) + away·k)/25`, whose remainder out of 25 can never be an
exact half, so the rounding mode cannot change the colour. A stop that already
clears the bar is not moved at all, so **every brand that passed renders
exactly what it rendered**: `example/` builds byte-identical across this change.

`TestAccentContrast` holds the sheet itself to the bar, resolved against every
brand `landingkit brand` prints today -- not against the `.toml` goldens, which
are kit.py's output and have no accent keys. There was a contrast test before
this one, for the gradient text alone; a flat colour on flat text had none.

A landing generated before v0.19.0 has no `accent` or `accentDark`, and the
sheet falls back to the raw stop, so it keeps what it has until it regenerates
its block.

### Measuring a pair of colours

`brand` measures the two pairs the kit itself uses. A landing that is **not** on
the kit still has text on a background, and those are the pages nobody can
check, so those are the pages that drift:

```
$ landingkit contrast '#0b1418' '#4f46e5' '#6366f1'
#4f46e5 on #0b1418  2.96:1  under
#6366f1 on #0b1418  4.17:1  under (large text only)
```

Exit 0 when every foreground clears 4.5:1, 1 when one does not, 2 on a colour
it cannot read. The maths is the one `brand` and the sheet's tests already use,
exported rather than copied -- a second implementation is a second answer, and
recomputing a ratio by hand is how this fleet once recorded 3.61 where the
number was 3.77.

`statsEnd` and `bandText` were the last cyan literals in the rules (`#cdf1fa`,
`#d8f3fb`). The sheet keeps those as their defaults, so a site without
`[params.brand]` renders the same `<style>` block as before -- checked by
building `example/` before and after and diffing. A landing whose block was
generated before v0.3.0 keeps the cyan for those two until it adds the two
lines `landingkit brand` now prints. Both fractions are multiples of 4 %, so no
channel lands on a .5 and the rounding mode cannot matter; the test checks every
channel value against integer arithmetic, and the logos' two new lines against
a reference computed from kit.py's `bright` without calling the Go rule.

### Gradient text: `--grad-text` (v0.5.1)

The hero's accent line, the performance hero's accent and the stat figures
are text painted with a gradient. `--grad` carries white text on buttons and
bands, so it cannot be used for text that sits on the page's own background.
In v0.5.0 the accent line was painted with `--grad` (base→deep) in dark mode
too, and was nearly invisible: go-slides' indigo on `#0b0e14` reached
**1.2:1**, and no organisation reached 4.5:1. `--grad-text` has a value for
each theme, built from the brand tokens with `color-mix()`:

| theme | stops |
|:--|:--|
| light | `base` darkened by 15 %, then `deep` |
| dark | `chipFgDark`, then `bright` with 30 % white |

A browser without `color-mix()` gets `base`→`deep` in light mode and a
plain `chipFgDark` in dark mode.

`TestGradientTextContrast` reads the sheet, resolves it for the kit's
defaults, for every logo in `testdata/logos` and for go-slides' indigo, and
requires every stop to reach **4.5:1** against `--bg` in light mode and in
both dark modes (system and toggle). That is SC 1.4.3's threshold for body
text; the accent is large text, which needs only 3:1. Today's lowest stops:

- light: 4.95:1 (go-widgets' teal, whose `base` alone is 3.74:1);
- dark: 5.66:1 (go-slides).

The test fails on v0.5.0's sheet.

This is the Go port of the `kit.py` that lived beside the partials. Its output
is tested **byte for byte** against kit.py's on the ten landings' logos and two
synthetic ones (`cmd/landingkit/testdata/logos`), and was cross-checked on 1500
random gradients with no difference. Two things had to be ported exactly:

- Python's `round()` is **half to even**. Ties are real: a bright channel that
  is a multiple of 10 puts `chipBorder` on an exact .5. Rounding half up
  differed from kit.py on 725 of the 1500 random logos, and
  `testdata/logos/tie-dark-first.svg` keeps that from coming back.
- Go may fuse `x*y + z` into one instruction on arm64, ppc64 and s390x, which
  skips a rounding Python performs, so each such product is wrapped in an
  explicit `float64()`. A mutant without the guards matched kit.py on all 1500
  logos on darwin/arm64, so this is insurance the spec calls for rather than the
  fix of an observed difference.

## The fork ribbon

```
{{ partial "fork-ribbon.html" "https://github.com/<org>/<repo>" }}
```

right after `</header>`. It is the "Fork me on GitHub" ribbon (github.blog,
2008) drawn in CSS with the brand gradient instead of the original PNGs, so it
follows the theme. It REPLACES the nav bar's GitHub button, and the hero has no
"Browse the source" button: all three led to the same place.

## The Digital Commons band (v0.23.0)

A second band in the same corner, outside the fork one and at the same 45°, so
the two read as a pair. "Fork me on GitHub" says the code can be taken; this
says what it is taken into.

```go-html-template
{{ partial "fork-ribbon.html" "https://github.com/<org>/<repo>" }}
```

⭐ **Nothing to add since v0.29.0: `fork-ribbon.html` emits both bands**, so the
call every landing already makes delivers it. There is precedent —
`theme-toggle.html` calls `mantra.html`, which is how the licence strip reaches
every landing without any of them asking.

⛔ **A layout that calls `commons-ribbon.html` as well gets two bands.** Drop the
explicit call; `landingkit check` refuses the doubled page.

⛔ **This is the fix for what v0.28.0 shipped.** That release turned the band on
"by default" and it reached only the layouts calling `commons-ribbon.html` — this
kit's `example/`, and almost nobody else. ~320 landings wrote their own
`layouts/index.html` before the band existed and call the fork ribbon alone, so
the pin bump gave them the band's stylesheet rule and **no band**: measured on
the first one bumped, `go-numerics.github.io` served `commons-ribbon` once (the
CSS) and "Digital Commons" not at all.

Every case in CI built `example/` — the one layout that already did the right
thing — so the whole suite was blind to it. There is now
`example/layouts/forkonly.html`, which calls `fork-ribbon.html` and nothing else
from the ribbon family, shaped like the fleet's; if the band reaches that page it
reaches theirs.

⭐ **On for every landing since v0.28.0, and a landing says no with an empty
url.** It shipped opt-in in v0.23.0, on a misreading: what belongs to one
organisation is the **menu's** list of sibling sites, not the band. What the
band names is true of every landing the kit builds, so it is the kit's to put
there.

```toml
[params.commons]
  url = "https://example.org/what-this-is-part-of"   # point it elsewhere
  url = ""                                           # and this turns it OFF
```

Unset, it points at
[the Wikipedia article](https://en.wikipedia.org/wiki/Digital_commons) — not at
a page of ours, which would make the band an advertisement for ourselves
instead of a statement about what the code is part of.

⛔ **`isset`, not a `default` pipeline**, and that is the whole opt-out:
`default` treats `""` as absent and would hand the refusing landing the band
anyway. Writing it that way leaves the Go suite green, so the hugo lane builds
the example three ways — nothing written, `url = ""`, and a url of the site's
own — and reads the **built page and its stylesheet** each time.

**A landing that refuses it gets the page and the stylesheet it had, byte for
byte**; CI compares that build against the base branch.

⭐ **The band carries a pair of scales (v0.27.0)**, the Octicons `law`, before
the words. It is decorative (`aria-hidden`): the link already carries
`aria-label="Digital Commons"`.

⛔ **There is no Digital Commons logo to use, and the kit must not invent one.**
"Digital Commons" is a **trademark of Elsevier/RELX** — the bepress
institutional-repository platform — and the commons the band points at is the
Wikipedia subject of the same name, which has no emblem. A mark that is
somebody's product, on twelve organisations' landings, is the one mistake this
band must not make. Scales say "held in common, under terms" and belong to no
one. Like every icon the fleet ships, it is copied verbatim from a licensed set
with the commit it came from (`layouts/partials/icons/law.html`, MIT).

⛔ **The two partials go on one line, with nothing between them.** The second
one emits its own leading newline when it emits anything, and nothing at all
when the site sets no `url` — so on a line of its own it would leave a blank
line behind for every site that never asked for it.

⚠ **One partial answers for both the band and its CSS.** `commons-url.html` is
where the default and the opt-out live; `commons-ribbon.html` emits the band
from it and `styles.html` guards the `.commons-ribbon` block on it, so a
stylesheet carrying the rule beside a page carrying no band is unreachable.
`landingkit verify` compares the `<style>` block as text, which is why that has
to be exactly true.

## The title's menu of sibling sites (v0.23.0)

The top bar's title, with the organisation's other sites hanging from it.

```
{{ partial "brand-menu.html" . }}
```

in place of `<a class="brand" href="/">{{ .Site.Title }}</a>`.

```toml
[[params.siblings]]
  name = "go-pdfkit"
  url  = "https://go-pdfkit.github.io"
  icon = "https://go-pdfkit.github.io/favicon.svg"   # optional (v0.25.0)

[[params.siblings]]
  name = "go-slides"
  url  = "https://go-slides.github.io"
```

With no `[[params.siblings]]` it IS that anchor, character for character, so a
landing can adopt the partial before it has anything to list.

⭐ **`icon` is optional and decorative (v0.25.0).** An entry without one is the
plain name it was. With one, the `<img>` is 20px — a menu row is not a masthead
— and carries an empty `alt` with `aria-hidden`: the link's text already says
where it goes, and a screen reader announcing "go-pdfkit logo, go-pdfkit" says
it twice.

⭐ **Every row ends with an ↗ (v0.26.0)**, the Octicons `arrow-up-right`, to say
the link leaves this site. It is `aria-hidden` for the same reason as the icon,
and the kit draws no icon by hand: the glyph is copied verbatim from
primer/octicons with the commit it came from, MIT, beside `OCTICONS-LICENSE`.

⛔ **The site's own home is not in the list (v0.25.0).** It was, on the
reasoning that the title had been a link to `/` and should not silently lose
it — but a reader is already on that page, and an entry that goes nowhere is
one more row to read past. Opening the menu is what the title does now.

⛔ **A bar with a logo passes it in (v0.24.0).** v0.23.0 shipped this partial
writing the title and nothing else — the example's bar is a bare title, so that
looked finished — and the first landing to adopt it would have lost its logo:

```
{{ partial "brand-menu.html" (dict "ctx" . "glyph" "/favicon.svg" "glyphAlt" "<org> logo") }}
```

`width` and `height` are the kit's 32, because `.glyph` is. Called with a page
context instead of a dict it is exactly what v0.23.0 rendered, so nothing
written against that release has to change.

It is a `<details>`, not a script: the bar already works without JavaScript and
this keeps it so. A disclosure opens on click and on Enter or Space, closes on
Escape, and is announced as a button with its expanded state — the behaviour a
hand-rolled menu has to re-implement and usually half-implements. The first
item is the site's own home, which is what the title linked to before, so
nothing the bar could do is lost.

⚠ **The list is the landing's own.** Which sites are siblings is a fact about
an organisation, not about the kit, and a default would put one organisation's
neighbours on another's bar.

## The loading carousel

A WebAssembly playground downloads megabytes before its editor is ready.
`loading-carousel.html` shows, during that wait, cards of what the project
does: a picture, one line, and a link to the documentation. It is fed by a
list of cards and costs nothing until it shows.

```go-html-template
{{ partial "loading-carousel.html" (dict
     "cards"    site.Data.playground_cards  // [{title, text, href, img?}]
     "pictures" "/playground/cards/"        // a card without img: <pictures><n><ext><suffix>
     "ext" ".jpg" "suffix" "?v=<deploy sha>"
     "label"    "What go-slides does"        // the region's name
     "start"    "Start the playground"       // the button that waits for a reader
     "fade"     "pg-placeholder") }}         // the element faded away (default: the carousel)
```

The page's loader tells it two things:

```js
landingkitCarousel.downloaded();          // the large download is over
landingkitCarousel.done(reveal, onWait);  // ready: reveal() shows the page
```

- **Shown only while the download is still going after 300 ms** (`delay`). A
  cached module is downloaded at once, so it never flashes the carousel,
  whatever its compile then takes. Measuring elapsed time instead flashed it
  on a slow CI runner.
- **`"signal" true` (v0.18.0): counted from the download, not from the
  page's script.** The delay above is counted from the script, so a runtime
  that is merely slow to start (a worker booting on a loaded runner, reading
  a cached 30 MB module) can pass 300 ms before it has said `downloaded()`,
  and flashes the carousel for a download that never happened. go-notebook's
  playground did, on CI. With `signal`, the carousel waits for
  `landingkitCarousel.downloading()`, which the page calls when the bytes
  really are coming over the network (a cache probe missed), and counts the
  300 ms from there. A cached module never calls it, and never shows the
  carousel, however slow the machine. A page that does not set `signal` is
  unchanged, and `downloading()` is then a no-op, so a loader may call it
  anyway. `state.downloading` exposes it for a test. In Go,
  `Carousel{Signal: true}`.
- **WAI-ARIA APG carousel pattern:**
  - a labelled region, the rotation button first;
  - slides as labelled groups;
  - dots as buttons, the current one `aria-disabled`;
  - `aria-live` off while rotating;
  - hover pauses, focus stops, and only the button starts it again.
- **`prefers-reduced-motion`**: no rotation, no animation, no fade.
- **At the end** it fades away, unless the reader is in it (hovering,
  focused, or a click in the last 6 s): then `onWait()` is called and a
  Start button waits.
- **Nothing is fetched unless it shows**: the pictures are lazy, and only
  the next card's is preloaded. `landingkitCarousel.state` exposes `shown`,
  `downloaded`, `advanced` and `startShown` for a test.

### On a page Hugo does not build (v0.12.0)

A playground page written by a Go program cannot call a partial.
`landingkit.LoadingCarousel` executes **the same partial file** with Go's
`html/template` and the few Hugo functions it calls (`default`, `add`,
`dict`, `i18n`, `safeHTML`, `safeJS`), so there is one carousel, not a copy:

```go
html, err := landingkit.LoadingCarousel(landingkit.Carousel{
	Cards:    []landingkit.Card{{Title: "Cells", Text: "…", Href: "https://…"}},
	Pictures: "cards/", Ext: ".svg", Suffix: "?v=" + version,
	Label:    "What go-notebook does", Start: "Open the notebook",
	Fade:     "loading",
	Lang:     "en", // the kit's words, from i18n/<lang>.yaml
})
```

A zero field takes the partial's default, as an absent key does in Hugo. The
page supplies the variables `styles.html` defines (`--line`, `--bg-soft`,
`--ink`, `--slate`, `--accent`) and calls `downloaded()` and `done()` as
above. `testdata/loading-carousel.golden.html` is the Go rendering of
`example/`'s cards, and CI's hugo job checks that the page Hugo builds from
them holds it **byte for byte** (`TestLoadingCarouselIsHugos`).
go-notebook/playground's `cmd/build` uses it.

`example/carousel/` uses it with a pretend download (`?cached=1` for a
cached one). go-slides.github.io's playground uses it, and
`browsertest/tour.cjs` there drives it in Chrome: throttled, hovered,
reduced motion and cached. The **go-tex** and **go-fft** playgrounds share
the same loader and can use it the same way.

## The hero carousel (v0.5.0)

The hero's terminal picture can become a carousel of cards: a picture, the
terminal itself, or a short caption with a link. Adopting it changes
nothing until cards are listed:

1. move the hero's `<div class="term">…</div>` into
   `layouts/partials/hero-terminal.html`;
2. call `{{ partial "hero-carousel.html" . }}` where it was.

With no cards the partial renders `hero-terminal.html` and nothing else.
CI builds the same page both ways and compares them byte for byte. Cards
come from the page's `hero.cards`, else from the site's:

```toml
[params.hero]
  interval = 6000                     # ms between cards
  label = "go-slides in pictures"     # the region's name
[[params.hero.cards]]
  terminal = true                     # the landing's hero-terminal.html
[[params.hero.cards]]
  terminal = "ruby"                   # a second terminal: hero-terminal-ruby.html (v0.11.0)
  title = "Ruby cells"                # the card's name for assistive technology
[[params.hero.cards]]
  img = "/img/hero/editor.png"        # with its intrinsic size
  width = 1200
  height = 750
  alt = "The playground's editor"
  caption = "Write a deck in your browser"
  href = "/playground/"
[[params.hero.cards]]
  title = "VS Code"                   # a caption card
  text = "The same preview beside your Markdown."
  href = "https://…"
  more = "Install"                    # the link's text (default "Read more")
```

- **More than one terminal (v0.11.0).** `terminal = "<name>"` renders the
  landing's `layouts/partials/hero-terminal-<name>.html`, so a second example
  is a real terminal, its text selectable and searchable, rather than a
  picture of one (go-notebook.github.io shows a notebook with Ruby cells and
  what it printed). The name selects a template, so it must be lower-case
  letters, digits and single hyphens; anything else (`../x`) fails the build.
  `terminal = true` is unchanged, byte for byte.
- **No layout shift.** Every card sits in the same grid cell, so the hero
  takes its tallest card's size from the first paint.
- **LCP no worse.**
  - The first card renders as written: a first image is eager and
    `fetchpriority="high"`.
  - The other cards' images wait in `data-src`. The next card's image is
    fetched after the page's `load`, and each later one just before it
    shows.
- **WAI-ARIA APG carousel pattern**, as for the loading carousel. In
  addition, ←/→ move between cards, and hidden cards are `aria-hidden` and
  out of the tab order.
- **`prefers-reduced-motion`**: no rotation and no fade.
- `window.heroCarousel` exposes `show(n)`, `index` and `stopped`, for a test.
  go-slides.github.io's `browsertest/hero.cjs` drives the carousel in Chrome.

## The mantra strip (v0.5.0)

Under the top bar of every page, two chips state what the fleet's code is:
`LICENSE=BSD-3-Clause` and `CGO_ENABLED=0`. The licence uses its SPDX
identifier.

**Since v0.7.0 the chips are text.** `mantra.html` renders them as
`<code class="mantra-chip">` elements. `theme-toggle.html`, which every
landing calls inside its nav bar, calls it, so a landing needs no change.
Up to v0.6.0 they were CSS generated content (`.nav::before{content:"…"}`).
That looked right in a screenshot, but nothing could select, search, index
or reliably read it, and a page check reading text found neither value. CI
and `TestMantra` now fail if the chips stop being text nodes.

```toml
[params.mantra]
  show = false                                        # an organisation for which it is not true
  items = ["LICENSE=Apache-2.0", "CGO_ENABLED=0"]     # or other values: at most four
```

- **On by default.** Turn it off with `show = false`, or replace the values
  with `items`.
  - Items are checked at build time: at most four, made of
    `A-Za-z0-9_.=:+/, -`, and up to 40 characters each.
- **The build flag comes first, and that is the kit's job (v0.27.0).** A chip
  whose name starts with `CGO_ENABLED` is moved to the head of `items`,
  whatever order the landing wrote; the rest keep their order. Nothing to
  configure, and nothing a landing can do about it.

  The chips are laid two to a row, so their order **is** their grouping.
  Written in config order, go-tex's four came out

  ```
  LICENSE=BSD-3-Clause   CGO_ENABLED=0
  macros: LPPL-1.3c      fonts: OFL-1.1
  ```

  — the build flag between the licences, so a reader counting them had to
  hunt for the third. `CGO_ENABLED` says how the code is **built**; the rest
  of a typical strip says what it is licensed **under**. That grouping is a
  property of what the chips mean, not of who wrote them down, so it is held
  once here for every landing rather than in twelve configs.

  Matched by **prefix**, not by `CGO_ENABLED=0`: a landing that builds with
  cgo writes `CGO_ENABLED=1` and is hoisted too. A chip that merely mentions
  the flag further along (`needs CGO_ENABLED=0`) is not. CI builds the
  example with the flag last, absent, mid-chip and set to `1`, and reads the
  rendered rows.
- **Data under another licence gets its own chip (v0.6.0).** The code chip
  stays, and a third or fourth chip names the data and its licence:

  ```toml
  [params.mantra]
    items = ["LICENSE=BSD-3-Clause", "CGO_ENABLED=0", "fonts: OFL-1.1, Bitstream-Vera"]
  ```

  The third and fourth chips are drawn on the nav's `.wrap`. On a screen
  too narrow for all of them on one row, each data chip takes a row of its
  own under the code's two.
- **Said once.** With the strip on, a landing does not repeat the licence or
  `CGO_ENABLED=0` in its footer or body. A mention the landing keeps for
  pages without the strip asks the kit:

  ```go-html-template
  {{ if not (partial "mantra-on.html" .) }}BSD-3-Clause · CGO_ENABLED=0{{ end }}
  ```

  `styles.html` asks `mantra-on.html` the same question, so the two always
  agree. No kit partial mentions either value outside the strip, and a test
  holds that.
- **The architectures the tests run on, a line of their own (v0.22.0).**
  Under the chips, "Tested on" and one chip per `GOARCH`:

  ```toml
  [params.mantra]
    goarch = ["amd64", "arm64", "riscv64", "loong64", "ppc64le", "s390x"]
  ```

  Each value must be a `GOARCH` Go knows and appear once, or the build
  fails. Claim only what CI RUNS (native or emulated test lanes), not what it
  cross-compiles. The bar grows by one row (two on a phone, where six names
  wrap); unset, the page is byte for byte the one before. The label is
  translated (`kit_goarch`). With the line on, a landing does not list the
  architectures again in its body: `landingkit check` fails a footer, hero
  sub-text or feature card naming two or more of them (one name, such as the
  machine a benchmark ran on, is not a repeat).
- **Feature cards are read too (v0.22.0).** A "Pure Go, CGO=0" or
  "BSD-3-Clause" card says the strip again, and `check` fails it like the
  footer.
- **Turned off for one page** with `mantra: false` in its front matter.
- **Always off on a `layout: playground` page**, whose stage is fixed under
  the bar.
- **The mantra off gives the page of v0.4.0, byte for byte.** CI checks this
  against the base branch.

Only claim what is true. Before turning the strip on, check the
organisation's licences (`gh api repos/O/R/license`) and its cgo use.
`go run github.com/go-fleettools/fleettools/cmd/mantracheck@latest <org>`
does both checks.

## The red button: `btn-try` (v0.9.0)

A call to action that must stand out ("Try it in your browser"). It is opt-in:
call `{{ partial "btn-try-style.html" . }}` after `styles.html` (a second
`<style>`, so `landingkit verify` still reads the kit's sheet first) and give
the link `class="btn btn-try"`, with the icon, as the documentation button has
its book: `<a class="btn btn-try" href="…">{{ partial "icons/browser.html" . }}Try it in your browser</a>`
(decorative, `aria-hidden`; v0.10.0). A site that does not call it renders as it did.

Red `#dc2626`, white text 4.83:1; hover `#c52222`, 5.79:1; keyboard focus a
2px outline in `--ink`, offset 2px, at least 3:1 against the page and the
button in both themes. `TestBtnTryContrast` computes all of these from the
sheet and `TestBtnTryIsOptIn` keeps the variant out of every other partial.

## The hero's call-to-action row: the kit's order (v0.14.0)

The two coloured buttons under the title are the documentation button (the
primary, blue `btn-primary`) and, where there is a playground, the red
`btn-try`. **The kit's order is: docs, then try, then the plain `btn-ghost`
links.** go-slides.github.io (`layouts/index.html`, the docs button above the
`btn-try` one) and `example/` already followed it; nothing wrote it down, and
go-wasmcontainers' landing had the red button first.

It is enforced twice:

- **The kit renders the row.** List the buttons in `[[params.cta]]`, in any
  order, and put `{{ partial "cta.html" . }}` where the row goes:

  ```toml
  [[params.cta]]
    kind  = "docs"      # docs | try | github | link
    href  = "https://example.github.io/docs/"
    label = "Read the documentation →"
  ```

  It comes out `docs`, `try`, `github`, `link`, whatever the order of the list;
  an unknown `kind`, or a button without `href` and `label`, fails the build.
  The words are the site's (params are per language). A `try` button still
  needs `{{ partial "btn-try-style.html" . }}` after `styles.html`.
- **`landingkit check` reads the built page.** For a landing that writes its
  row by hand, it fails when a `btn-primary` comes after a `btn-try` or a
  `btn-ghost`, or a `btn-try` after a `btn-ghost`, in a `.cta` row. The
  success line says how many rows it read. `TestCheckFailsTryBeforeDocs` plants
  the old go-wasmcontainers row and must fail; the rows in the kit's order must
  pass.

### Only the kit writes the row (v0.21.0)

The order did not keep the landings alike. go-numerics and go-ndarray wrote
their rows by hand, in the right order, and both put "Try it in the browser"
in a ghost button instead of the red `btn-try`, one of them without its icon.
So `landingkit check` now also fails:

- a `.cta` row without `data-kit-cta`, the mark `cta.html` writes on its row:
  **a row written by hand is refused**, whatever it contains;
- in any row, a link whose address contains `playground` that is not `btn-try`;
- a `btn-primary` or `btn-try` button without its icon (an `<svg>`).

Each message names the fix: `[[params.cta]]` and `{{ partial "cta.html" . }}`.
`TestCheckFailsARowTheKitDidNotRender` plants the five shapes of the defect; with
the new check removed, all five pass, which is how the test is known to bite.
This is a breaking change for a landing that writes its row by hand and runs
`check`: it goes red on the version bump, with the fix in the message.

### Measuring the fleet: `landingkit audit` (v0.21.0)

`check` is a gate only where a landing's CI runs it. `audit` applies the same
rules to the PUBLISHED pages, by URL, without a clone:

```sh
gh api --paginate user/orgs --jq '"https://" + (.[].login | ascii_downcase) + ".github.io/"' > fleet.txt
landingkit audit -f fleet.txt          # or: landingkit audit <https-url>...
```

One line per page: `ok` (with the number of hero rows read), `DRIFT` with each
finding, or `UNREAD` with the reason; then a count. An unreadable page fails the
run, never passes it. https only (redirects too), 15 s and 8 MiB per page, at
most 5 redirects. First run, 2026-11-11, 371 org pages: 33 ok, 308 drifted,
30 unread; 310 hand-written rows (no landing used `cta.html` yet), 153 facts
said twice beside the mantra strip, 5 playground links that are not `btn-try`
(go-ndarray, go-numerics, go-slides among them), 4 buttons without their icon.

Each readable page also reports the landingkit version its footer says
(`kit v0.36.0`, `kit (local)`, or `kit none` when it has no line; see
[the version line](#the-kit-version-in-the-footer-unreleased)), and the run ends
with a tally such as `kit versions: none x290, v0.35.0 x3, v0.36.0 x2`, so drift
across the pins is one line. A missing line is information, not drift.

## The kit version in the footer (unreleased)

The kit has no footer of its own: each landing writes `<footer>`. So the version
line is a partial a landing calls inside its footer, and a landing that does not
gets the page it had, byte for byte:

```html
<footer><div class="wrap"><span>© the authors</span>{{ partial "kit-version.html" . }}</div></footer>
```

It renders `landingkit v0.36.0`, linked to
`https://github.com/go-fleettools/landingkit/releases/tag/v0.36.0`, in the
sheet's `--slate` (7.58:1 on the light background, 7.66:1 on the dark, checked
with `landingkit contrast`; the footer's own `--muted-2` is 3.11:1 on light).
The colour is inline, so `styles.html`, which `landingkit verify` compares as
text, does not change.

It reads `hugo.Deps` (<https://gohugo.io/functions/hugo/deps/>) for the module
`github.com/go-fleettools/landingkit`. A tag links to its release; a
pseudo-version (a branch or commit pin) is shown as is and links to the commit;
a `replace` to a local directory, or no such dependency, prints
`landingkit (local)` without a link, because the `Version` of a replaced module
is the replaced one's (this repository's example go.mod says v0.14.0). It never
fails the build.

To get it a landing bumps its pin to the release that ships the partial
(`hugo mod get github.com/go-fleettools/landingkit@<tag>`) and adds the call to
its footer. `landingkit check` WARNS, and still exits 0, for a site that has a
footer and no such line: it is opt-in, so every landing starts without it and a
failing gate would block the bump that offers it.

There is no CHANGELOG file in this repository: release notes live in the
`(vX.Y.Z)` headings of this README, and this section is the entry for the next
release.

## Languages (v0.8.0)

A landing in one language is **exactly the page it was**: the words the
partials write moved into `i18n/en.yaml`, and the page built from them equals
the previous release's byte for byte (CI builds `example/` with both and
runs `diff -r`; `TestEnglishIsTheOldText` pins the strings). The other ~290
landings change by nothing, and need no change.

A landing that wants several languages declares them in `hugo.toml` and
writes a page per language; the kit does the rest:

```toml
defaultContentLanguage = "en"
defaultContentLanguageInSubdir = false   # English at the root, /fr/… for the others

[languages.en]
  label = "English"
  weight = 1
[languages.zh]
  label = "简体中文"      # each language in its own name
  locale = "zh-Hans"     # lang= and hreflang=
  weight = 2
```

- **The selector.** `theme-toggle.html`, which every landing calls inside its
  nav bar, renders `language-selector.html` before the theme button: a
  disclosure with the current language's name and a menu of every language,
  each linking to **the same page** in that language, or to that language's
  home when the page has no translation (Escape closes it, the arrows move in
  it, a click outside closes it). On a phone only the 🌐 shows.
- **`lang` and `hreflang`.** `styles.html` (in `<head>`) adds
  `<link rel="alternate" hreflang="…">` for each translation of the page, with
  `x-default` for the first language by weight. The landing's own
  `<html lang="en">` becomes
  `<html lang="{{ partial "html-lang.html" site.Language }}">`: the language's
  `locale` (`zh-Hans`, so that a browser draws the Han characters Chinese and
  Japanese share with the right glyphs), else its key.
- **The kit's words** (`i18n/<lang>.yaml`, keys `kit_…`) exist in English,
  French, German, Spanish, Italian, Polish, Brazilian Portuguese (`pt`),
  Russian, Ukrainian, Simplified Chinese, Korean and Japanese. A site's
  own `i18n/<lang>.yaml` overrides any of them; a language the kit has no file
  for falls back to English. `TestEveryLanguageHasEveryKey` holds the files to
  the same keys and the same placeholders.
- **CJK.** The language sheet gives `zh-Hans`, `ja` and `ko` a font stack that
  names the CJK system fonts (PingFang, Hiragino, Noto Sans CJK, Apple SD Gothic
  Neo, Malgun Gothic, Yu Gothic, Microsoft YaHei), and lets long runs wrap.
- **`landingkit verify` still passes.** The selector's and the CJK sheet is a
  **second** `<style>` block, which `verify` does not read (CI verifies
  `example-i18n/` against `example/`).
- **Hugo 0.158 or later** for a multilingual landing (`label`, `locale`,
  `hugo.Sites`). One language needs nothing new.

What a landing's own prose says in each language is the landing's: its
`i18n/<lang>.yaml` and per-language params. `example-i18n/` is the smallest
multilingual site.

## darkreader-lock

The page draws its own dark theme (`prefers-color-scheme` and the toggle). The
Dark Reader extension otherwise repaints it on top -- the hero's brand wash
vanished under it on go-fft while the same CSS showed on go-ndarray -- so
`styles.html`, which every landing includes in `<head>`, emits
`<meta name="darkreader-lock">` and Dark Reader stands down.

## Verifying a landing: text AND pixels

```
landingkit verify [-hugo "pkgx hugo@0.167.0"] [-chrome PATH] [-pixels=false] [-out DIR] <site> <ref-site>
```

It builds both sites with Hugo and fails unless both hold:

1. **Text:** the built `<style>` block equals the reference's once each site's
   brand values (and the sheet's cyan defaults) are masked. Any other
   difference -- a tinted surface, an extra rule -- fails.
2. **Pixels:** headless Chrome renders both pages, light AND dark, and the page
   background is sampled in the gutters, at the points where nothing but the
   page background is painted: every sample must equal the reference's
   background exactly. The theme is forced in both directions (headless
   Chrome otherwise inherits the host's appearance, and a first version compared
   dark against dark and called it light), and the reference itself must look
   like the requested theme, or the capture is declared wrong.

The pixel check is the one that found the defect: a colour-normalised CSS diff
had hidden go-fft's emerald backgrounds. It runs Chrome directly and decodes the
PNG with the standard library, so the module has no dependency at all.
`-pixels=false` runs the text check alone where there is no browser.

### Which pixels are the background

Up to v0.2.0 the samples were nine fixed points, `(4, 900)`, `(4, 1200)`
and so on. A tall full-width band at one of those heights -- go-embedded-ruby's
`.strip`, on `--bg-soft` -- then read as a different background and gave a
FAIL that was the band, not the page, on `main` as on any branch.

Now a probe (`cmd/landingkit/probe.js`) runs first, in a copy of the page
(`landingkit-probe.html` beside `index.html`, in the render directory; the page
itself is screenshotted unchanged). The candidates are the two gutters, x = 4
and x = 1275, every 50 px from y = 100. The probe keeps a candidate only when
**no element paints there**: it walks every element, not only those
`elementsFromPoint` returns, because that list skips `pointer-events:none`
and a transparent element on top would hide a painted one beneath. An element
paints at a point when the point is inside its box and it has a background
colour or image, or the point is on one of its borders, inside its box-shadow
or outline, inside replaced content (an image, an SVG, a form control), or
inside a `::before`/`::after` with a background. `html` and `body` ARE the
page background and never exclude anything. Chrome prints the result with
`--dump-dom`.

Then, per theme:

- fewer than 8 background points on either page is a FAIL: a page whose every
  gutter is covered is not passed for lack of evidence;
- the reference's points must all be one colour, or the probe let something
  through and the check says so instead of judging;
- every point the site kept must equal that colour.

`--dump-dom`'s window keeps room for browser chrome that `--screenshot`'s does
not (2313 px of viewport for 2400 asked, measured on Chrome 154), and a page
laid out at another height is another page wherever it uses `vh`. The probe
reports its viewport; the first probe learns the difference and every later
one asks for a window that much taller, so the probe and the screenshot lay
the page out at 1280 x 2400 both.

Builds and screenshots go to a new temporary directory, or to a new
`landingkit-*` directory that each run creates below `-out` (nothing already in
`-out` is written through or removed); either is **refused inside a git work
tree**, because a `.gitignore` entry does not stop `git add -f` or a fresh
clone from publishing a render.

CI proves both directions on every pull request, with real Hugo and real
Chrome: `example/` against itself must pass; a copy of it with a tall
full-width `.strip` band where the old points sampled must pass too (the false
FAIL above); and a copy with the background tinted `#f0fdf9` must fail both
checks.

## Checking every link: `landingkit links`

```
landingkit links [-attempts 3] [-wait 3s] [-timeout 25s] [-site https://o.github.io/] public
```

Every `http(s)` URL in the **built** site must answer 2xx or 3xx, redirects
followed. It reads the build rather than the layouts, because the layouts hold
template expressions (`https://github.com/<org>/{{ .name }}`), not URLs.
`img.shields.io` is skipped, since it renders anything asked of it. Each URL
gets three tries, because a single try detects flakes rather than dead links.
Binary files (a wasm, an image) are not scanned.

⛔ **A github.com blob link is checked on the raw host.** github.com answers
a program's request for `https://github.com/<o>/<r>/blob/<ref>/<path>` with
**503** most of the time: 3 attempts out of 3 on every Actions run, and 7 of 8
locally with curl's default User-Agent, while githubstatus was green. So a
checker that asks github.com goes red on any such link. A blob link claims
"this file exists at this ref", and
`https://raw.githubusercontent.com/<o>/<r>/<ref>/<path>` answers exactly that:
200 for a file, 404 for a missing one. `#anchor` and `?query` are stripped,
and every other URL is fetched unchanged. The output names the URL that was
probed (`(via …)`). This is the rewrite go-ndarray/docs#30 made in its own
checker. The tests prove an existing blob path passes and a missing one fails,
without ever asking github.com. CI also runs `links` on `example/`, which
links to a blob page, live.

⛔ **`-site <baseURL>`: an own-site URL passes when the build holds the file.**
A page that fetches its own data file (`{{ "x.json" | absURL }}`) links to a
URL that exists only after the deploy, so the live probe answers 404 on the PR
that adds it. With `-site https://example.github.io/`, a URL under that base
passes when the matching file (or `<dir>/index.html` for a trailing slash)
exists in the built directory, without a request. The built directory ALONE
decides: a URL under the base whose file is not built FAILS, even if the live
site still serves a stale copy (it is never asked). A `..` segment (also
`%2e%2e`) or a backslash (on every OS) is refused, also for a path under a
`-deployed-only` prefix (`gen/../old.json` is never probed live). Files that
exist only after deployment are named with
`-deployed-only <path>` (repeatable; a trailing `/` is a prefix; `/`, `.`, a `.` or `..` segment or a backslash in an entry is
refused) and are probed live. The base is compared with a trailing slash, so
`https://o.github.io.evil.example/` is not the site. Without `-site` nothing
changes.

`workflows/links.yml` is a template for a landing's link check. It runs
`go run github.com/go-fleettools/landingkit/cmd/landingkit links public`
without a version, so inside a landing that requires this module the version
comes from the landing's `go.mod`: Renovate's bump of the partials bumps the
checker with them.

### A rate limit is not a broken link (v0.7.1)

A 429 Too Many Requests ([RFC 6585 §4](https://www.rfc-editor.org/rfc/rfc6585#section-4)),
or a 503 that carries a `Retry-After` ([RFC 9110 §10.2.3](https://www.rfc-editor.org/rfc/rfc9110#section-10.2.3)),
means "not now", not "not found". Such a link is retried:

- each wait is the larger of an exponential backoff (`-wait`, then twice
  that, and so on) and what `Retry-After` asks for, in seconds or as an
  HTTP-date;
- no wait is longer than `-max-retry-after` (60 s by default).

If every try is rate limited, the link is reported `WARN … unknown`, with a
warning, and it does not fail the check. A 404, a 410, a 503 without
`Retry-After`, or no answer at all still fail. There is no allowlist: the
case that prompted this (go-llmflow's link to docs.vllm.ai, which answered
429 to the CI runner) needed none.

### What it does not see

Only the `<style>` block and the background. A landing whose `index.html`
differs -- a longer headline, an extra band -- passes; that is what
[landingdiff](https://github.com/go-fleettools/landingdiff) counts. Use both.

## Saying it once: `landingkit check` (v0.13.0)

```sh
landingkit check public
```

The mantra strip already says the licence and `CGO_ENABLED=0`. A landing that
also hard-codes them in its footer or in its hero sub-text (`<p class="sub">`)
shows every fact twice. `check` reads the BUILT site, finds the chips (the
strip's generated content, or the `mantra-chip` markup of earlier versions),
and exits 1 for each page whose footer or hero sub-text repeats a chip, its
licence value, or "Pure Go" when the strip carries `CGO_ENABLED=0`. A page
without the strip is not checked: its own mention is then the only one. The fix
is the pattern of `example/layouts/index.html`:

```go-html-template
{{ if not (partial "mantra-on.html" .) }}BSD-3-Clause · CGO_ENABLED=0{{ end }}
```

**A repeat stands alone (landingkit#46).** In a footer or a feature card, a strip
fact is a repeat only when it is the whole of a *footer segment* (the text between
middle dots or elements: `BSD-3-Clause`, `Pure Go, CGO_ENABLED=0`) or the whole of
a *card heading*. The same words inside a sentence that says something else are a
mention, and pass: `MFEM (BSD-3-Clause) is the design reference` (a third-party
licence) and `BSD-3-Clause wrapper · GPL-2.0 engine subtree` (a mixed licence).
The hero's sub-text keeps the substring rule, and so do the tested architectures.

The heading is not checked: "in pure Go" in an `h1` is the project's identity,
not the strip's fact. Add it to the landing's links workflow, next to
`landingkit links public`.

## No partial ends with a newline

A partial is pasted where it is called, and its final newline comes with it.
`icons/github.html` had one (and `icons/book.html` did not): inside
`<a class="btn">{{ partial "icons/github.html" . }} Source</a>` it put a
whitespace text node between the `<svg>` and the text. That is harmless in
`.btn`, an inline-flex with a gap (measured identical to 0.01 px), but a
landing that replaced its own copy, which had no newline, saw its built page
differ by a byte -- and a byte-for-byte comparison of two builds is how a
migration to the kit is proved. So since v0.3.0 **no partial ends with a
newline**, the block partials included, and `TestNoPartialEndsWithANewline`
fails on one that does. An editor that adds a final newline on save will be
caught there.

## What a landing says: what a module is FOR, never a count from a copy

A landing is a page written once and read for years, so anything on it that
is **copied** from somewhere else -- a list of the organisation's modules, a
count ("39 verbs"), a repository's description -- can only go stale. The
fleet's drift checks keep finding exactly that: verb lists missing the latest
verbs, "39 verbs" when there were 41, descriptions that the repository had
since rewritten. Nothing about the landing was wrong when it was written; it
became wrong by standing still.

So a landing says **what a module is for**, in words that stay true while the
module grows: "the `ls`, `cp` and `mount` of a filesystem you have only as an
image", not the list of its 41 verbs. When a figure or a list matters, link to
the place that owns it (the README, the package index, the releases page)
rather than restating it.

A possible future feature, **not built**: render the repositories'
descriptions from the GitHub API at build time (a Hugo `resources.GetRemote`
of `api.github.com/orgs/<org>/repos`, or a data file a workflow refreshes),
so that the one list a landing legitimately shows comes from its source on
every deploy instead of from a copy.

## An offline cache for a playground's wasm: `landingkit wasmcache`

A playground's wasm is tens of megabytes; a returning visitor should not
download it again, and should be told, not surprised, when a newer deploy is
out. The `wasmcache` package and `landingkit wasmcache` command are that,
once, for every playground (a Hugo landing's, or any other static site).

Run it on the BUILT site, after the step that writes the pages:

```sh
landingkit wasmcache -dir public -version "$GITHUB_SHA" \
  -scope /playground/ -scope /fr/playground/ \
  -asset 'playground/*.wasm' -asset playground/wasm_exec.js \
  -asset playground/index.html -asset fr/playground/index.html \
  -lazy playground/fonts/ \
  -exclude /api/
```

It writes, per scope, `wasmcache-sw.js` (the worker, the manifest and the
SHA-256 of every file inside it), and in the home directory (the first scope
by default) `wasmcache-client.js` and `wasmcache.json` (the version file). The
page adds `<script src="/playground/wasmcache-client.js"></script>` and, once
the app is ready, `if (globalThis.wasmcache) wasmcache.start({ lang, beforeReload })`.
`beforeReload` returns a promise that saves the user's work; the reload waits
for it. A site built without the step has no script and no worker: nothing
changes.

What it does, and what it refuses:

- **First visit**: the page downloads as it always did; then the worker
  stores each listed file under `<name>-<build>`, each checked against its
  hash (the HTTP cache answers first, so the wasm is not downloaded twice).
- **`-lazy` files** (an export engine, fonts for one language) are not
  downloaded in the background: the first request is verified, stored and
  served, and the next visit has it.
- **Later visits**: the listed files, the page included, come from the cache
  with no request. The hash is checked again on every read: a corrupt or
  truncated entry is deleted, the network answers, and the entry is rewritten.
  It never breaks the page.
- **A newer deploy**: the page asks `wasmcache.json` (`cache: no-store`) at
  start, when the tab becomes visible and every ten minutes, and compares its
  `version` with the running one. If it differs the new worker installs beside
  the old and a non-blocking prompt (`role="status"`, fixed corner, English,
  French, German, Spanish, Italian, Portuguese, Polish, Russian, Ukrainian,
  Chinese, Japanese, Korean; `strings` overrides it) offers Reload. Nothing
  reloads by itself. Reload runs `beforeReload`, switches workers and
  reloads; the old build's cache is deleted when the new one activates. If
  the new worker cannot install, Reload unregisters the old one and its cache
  so the network answers.
- **An unchanged file is not downloaded again.** When the new worker installs,
  each listed file is first looked for in the other caches of this playground
  (`<name>|<other build>`): an entry with the same size and SHA-256 as the new
  manifest is copied, and the hash is checked again on that copy. An entry
  that does not match, or cannot be read, is not reused: the file is fetched
  and checked as before. A deploy that changes `worker.js` therefore downloads
  `worker.js`, not the wasm. A `-lazy` file the old build had stored is copied
  the same way; install never fetches a lazy file. The old cache is deleted
  only when the new build activates, after the new cache is complete.
- **Never**: the worker answers only a GET for a path in the manifest. An
  `-exclude` prefix (`/api/` by default) is never listed (generation fails if
  an asset is under one); a request with an `Authorization` header, a Range
  request, a POST and any other origin pass through untouched, with no
  `respondWith`. Files are fetched without credentials, and a redirect, an
  opaque or a non-200 answer fails the install, so a page behind a login is
  never stored.
- **Scope**: one worker per `-scope`, served from that directory, so it
  controls that path and no other (GitHub Pages cannot send
  `Service-Worker-Allowed`). A stored file's headers are rebuilt, not copied:
  `Content-Type` from its extension, plus the security headers the host sent
  (`Content-Security-Policy` and its report-only form, `X-Frame-Options`,
  `Permissions-Policy`, `Referrer-Policy`, `Cross-Origin-Opener-Policy`,
  `Cross-Origin-Embedder-Policy`, `Cross-Origin-Resource-Policy`,
  `X-Content-Type-Options`); every other header is dropped.
- **The code is shared, the cache is not.** Each playground has its own `-name`
  (default `wasmcache:<home>`), so its Cache Storage names are
  `<name>|<build>`, its own scope and its own version file. A worker opens,
  reads and deletes only caches that start with its own `<name>|` (`|` cannot be
  in a name, so one name is never the prefix of another), and answers only its
  own manifest. Two playgrounds on one `github.io` origin never read, rewrite
  or delete each other's entries; the kit's `--neighbour <page>` asserts it.
  A name is restricted to `[A-Za-z0-9._:/-]` (it is embedded in a script the
  worker generates); anything else is refused at generation.
- **The recovery page reloads at most once.** A navigation whose network copy no
  longer matches the manifest gets a constant "Updating…" page that removes the
  worker and this playground's caches and reloads with `?wasmcache-reset=1`
  (a query parameter rather than `sessionStorage`, which can throw or be
  blocked and would then loop). If the page still fails with the marker, it
  shows a static "clear this site's data" message and does not reload again.
  `wasmcache-client.js` removes the marker from the address bar. The kit makes
  `unregister` throw and asserts exactly one reload, then the message.
- A page that carries `?v=<version>` on its URLs (a deploy's commit) gets the
  cached copy only when the version is the worker's: a page of another deploy
  goes to the network.

`landingkit wasmcache testkit -out kit` writes `wasmcache-e2e.cjs`, the
browser tests (headless Chrome through `puppeteer-core`, like the other
`*.cjs`) a playground runs in its own CI against its built site:

```sh
CHROME=... NODE_PATH=.../node_modules node kit/wasmcache-e2e.cjs \
  --root public --page /playground/ --scope /playground/ \
  --asset /playground/playground.wasm --api /api/git/ --ready 'globalThis.appReady'
```

It checks the first visit and the scope, that the second load asks the server
for none of the cached files, that a corrupt and a truncated entry fall back
to the network and are repaired, that `/api/*` (with and without
`Authorization`) is never cached, that a bumped version shows the prompt in
12 languages without reloading, and that accepting it lands in the new build
with the work kept (`--prepare` and `--verify` take JS for the app's own
work) and the old cache gone. A last step builds a newer deploy in which one
file differs (`--changed <path>`, default a `worker.js`) and asserts that every
unchanged cached file is requested 0 times during the update, that a lazy file
the old build stored is copied and served with 0 requests, and that a
tampered old entry is not reused but fetched and hash-checked. The simulated
build serves the pages with `?v=<manifest version>` rewritten to its own
version, as a real deploy changes it, so the page after the reload asks for
its files with the new `?v=` and every request is counted. In a second scope
whose page loads a Worker script from another scope (`/fr/playground/` using
`/playground/worker.js`), that Worker's imports are not this scope's worker's to
answer: `--network <paths>` lists them, and neither the second load nor the
post-update check counts them. This repository runs it on a fixture site.

## Licence

BSD-3-Clause. The Octicons in `layouts/partials/icons/` are MIT, see
`layouts/partials/icons/OCTICONS-LICENSE`.
