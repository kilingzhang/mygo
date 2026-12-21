package markdown

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

var pathWords = regexp.MustCompile(`[^\s,]+/[^\s,]*[^\s,.]`)

// findPaths takes every word with a slash for a path.
func findPaths(text string) [][]TextSpan {
	var found [][]TextSpan
	for _, at := range pathWords.FindAllStringIndex(text, -1) {
		found = append(found, []TextSpan{{at[0], at[1]}})
	}
	return found
}

type linkApp struct {
	files  map[string]bool
	asked  []string
	opened []string
	o      Options
}

func newLinkApp(files ...string) *linkApp {
	a := &linkApp{files: map[string]bool{}}
	for _, f := range files {
		a.files[f] = true
	}
	a.o = Options{
		FindLinks: findPaths,
		TextLink: func(text string) (string, bool) {
			a.asked = append(a.asked, text)
			return "file:" + text, a.files[text]
		},
		OnLink: func(url string) { a.opened = append(a.opened, url) },
	}
	return a
}

func TestViewTextLink(t *testing.T) {
	a := newLinkApp("src/app.go", "docs/a.md")
	src := "Open src/app.go, then **docs/a.md** or no/such."
	tt := ui.NewTester(func(c *ui.Context) { View(c, src, &a.o) }, 600, 400)
	for _, path := range []string{"src/app.go", "docs/a.md"} {
		if err := tt.Click(path); err != nil {
			t.Fatalf("%v in %q", err, tt.Texts())
		}
	}
	if !slices.Equal(a.opened, []string{"file:src/app.go", "file:docs/a.md"}) {
		t.Errorf("opened %q", a.opened)
	}
	if err := tt.Click("no/such"); err == nil {
		t.Error("what TextLink does not take is a link")
	}
	// It's asked again as the view builds: what it learns of links.
	a.files["no/such"] = true
	tt.Frame()
	if err := tt.Click("no/such"); err != nil {
		t.Errorf("once known: %v", err)
	}
	// Cleared, it's all text again.
	a.o.TextLink = nil
	tt.Frame()
	if err := tt.Click("src/app.go"); err == nil {
		t.Error("still a link once TextLink is cleared")
	}
	if !tt.HasText("Open src/app.go, then docs/a.md or no/such.") {
		t.Errorf("text %q", tt.Texts())
	}
}

// A link found in the text is one like any other: it has the link's menu,
// and a selection over it copies the source.
func TestViewTextLinkMenuAndCopy(t *testing.T) {
	a := newLinkApp("src/app.go")
	a.o.LinkMenu = func(m *ui.Menu, url string) {
		if m.Item("Copy " + url).Chosen() {
		}
	}
	src := "Open **src/app.go** now."
	tt := ui.NewTester(func(c *ui.Context) { View(c, src, &a.o) }, 600, 400)
	if err := tt.RightClick("src/app.go"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !slices.Contains(menu, "Copy file:src/app.go") {
		t.Errorf("menu %q", menu)
	}
	tt.CloseMenu()
	r, ok := tt.Find("Open src/app.go now.")
	if !ok {
		t.Fatalf("text %q", tt.Texts())
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+r.W-1, r.Y+r.H/2)
	tt.Release(r.X+r.W-1, r.Y+r.H/2)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if got := tt.Clipboard(); got != src {
		t.Errorf("copied as Markdown %q, want %q", got, src)
	}
	if len(a.opened) != 0 {
		t.Errorf("selecting opened %q", a.opened)
	}
}

// The app's own chips keep their look where a link would be found.
func TestViewTextLinkLeavesChips(t *testing.T) {
	a := newLinkApp("src/app.go")
	a.o.InlineChip = func(text string) []InlineChip {
		if i := strings.Index(text, "src/app.go"); i >= 0 {
			return []InlineChip{{Raw: "src/app.go", Start: i, End: i + len("src/app.go")}}
		}
		return nil
	}
	tt := ui.NewTester(func(c *ui.Context) { View(c, "Open src/app.go now.", &a.o) }, 600, 400)
	tt.Frame()
	if len(a.asked) != 0 {
		t.Errorf("asked %q", a.asked)
	}
}

func TestViewTextLinkWholeWords(t *testing.T) {
	// Every shorter path exists, so linking a piece of a word would show.
	a := newLinkApp("/bin", "/srv/", "/srv", "docs/", "docs")
	for _, src := range []string{
		"`$HOME`/bin",                  // code, then more of the word
		"/srv/`name`",                  // the word going on into code
		"[home](https://x.test)/bin",   // a link, then more
		"/Users/<name>/bin",            // shown as written
		"/srv/{app}/bin",               //
		"run `docs/x` now",             // code is CodeLink's
		"see [docs/x](https://x.test)", // a link already
		"```\ndocs/x\n```",             // a code block
	} {
		a.asked, a.opened = nil, nil
		tt := ui.NewTester(func(c *ui.Context) { View(c, src, &a.o) }, 600, 400)
		tt.Frame()
		for _, asked := range a.asked {
			if a.files[asked] {
				t.Errorf("%q: asked about %q, a piece of it", src, asked)
			}
		}
	}
	// A path cut by formatting is read whole, and links whole.
	a = newLinkApp("docs/draft/a.md", "src/__init__.py", "pkg/__tests__/x.js")
	src := "docs/**draft**/a.md and src/__init__.py and pkg/__tests__/x.js"
	tt := ui.NewTester(func(c *ui.Context) { View(c, src, &a.o) }, 600, 400)
	for _, path := range []string{"src/__init__.py", "pkg/__tests__/x.js"} {
		if err := tt.Click(path); err != nil {
			t.Fatalf("%v in %q", err, tt.Texts())
		}
	}
	if !slices.Contains(a.asked, "docs/draft/a.md") {
		t.Errorf("asked %q", a.asked)
	}
}

func TestViewTextLinkAmongOtherText(t *testing.T) {
	a := newLinkApp("a/é.md", "b/c")
	a.o.ColorLiterals = true
	// An escape, an entity, a color, a footnote, math and a soft break
	// around and within the paths.
	src := "# a/é.md\n\nfill #fff then a/é.md[^1] \\* &amp; $$x$$ b/c\nmore\n\n| h |\n|---|\n| b/c |\n\n[^1]: note"
	tt := ui.NewTester(func(c *ui.Context) { View(c, src, &a.o) }, 600, 400)
	tt.Frame()
	links := 0
	for _, e := range tt.AccessAll() {
		if e.Role == ui.RoleLink && (e.Name == "a/é.md" || e.Name == "b/c") {
			links++
		}
	}
	if links != 4 {
		t.Errorf("%d links in %q", links, tt.Texts())
	}
}

func TestViewTextLinkStreaming(t *testing.T) {
	a := newLinkApp("src/da", "src/data.txt")
	a.o.Reveal = &Reveal{Unit: AtOnce, Fade: -1}
	var src string
	done := false
	tt := ui.NewTester(func(c *ui.Context) {
		if done {
			View(c, src, &a.o)
		} else {
			Stream(c, src, &a.o)
		}
	}, 600, 400)
	for _, part := range []string{"Saved src/da", "ta.txt"} {
		src += part
		tt.Frame()
		if len(a.asked) > 0 {
			t.Fatalf("asked %q of a word being written", a.asked)
		}
	}
	// The reply done, its last word is whole.
	done = true
	tt.Frame()
	if err := tt.Click("src/data.txt"); err != nil {
		t.Fatalf("%v in %q", err, tt.Texts())
	}
	// Once something follows a word, it is asked about while streaming.
	done, src, a.asked = false, "", nil
	for _, part := range []string{"Saved src/data.txt", " and more"} {
		src += part
		tt.Frame()
	}
	if !slices.Contains(a.asked, "src/data.txt") {
		t.Errorf("asked %q", a.asked)
	}
}

func TestViewTextLinkFading(t *testing.T) {
	a := newLinkApp("src/app.go")
	src := "Open src/app.go and then read the rest of it."
	tt := ui.NewTester(func(c *ui.Context) { Stream(c, src, &a.o) }, 600, 400)
	for range 600 {
		tt.Advance(16 * time.Millisecond)
	}
	if err := tt.Click("src/app.go"); err != nil {
		t.Fatalf("%v in %q", err, tt.Texts())
	}
	if !tt.HasText(src) {
		t.Errorf("text %q", tt.Texts())
	}
}
