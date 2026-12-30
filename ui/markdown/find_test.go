package markdown

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

var pathLike = regexp.MustCompile(`[a-z]+/[a-z]+\.go|#[0-9a-f]{6}\b`)

// finder finds paths, as links to file:, and colors, as an object. known is
// asked for each path.
func finder(asked *[]string, known func(string) bool) func(string) []Found {
	return func(text string) []Found {
		*asked = append(*asked, text)
		var out []Found
		for _, m := range pathLike.FindAllStringIndex(text, -1) {
			word := text[m[0]:m[1]]
			switch {
			case word[0] == '#':
				out = append(out, Found{Start: m[0], End: m[1], Dest: "color:" + word, Object: &InlineObject{Width: 60, Height: 10}})
			case known(word):
				out = append(out, Found{Start: m[0], End: m[1], Dest: "file:" + word})
			}
		}
		return out
	}
}

func TestFindMakesLinksOfText(t *testing.T) {
	var asked, opened []string
	src := "看看 src/main.go, **ui/view.go** and `cmd/x.go`, not [a/b.go](https://x.dev) or #ff8800."
	tt := ui.NewTester(func() {
		View(func() string { return src }, &Options{
			Find:   finder(&asked, func(string) bool { return true }),
			OnLink: func(url string) bool { opened = append(opened, url); return true },
		})
	}, 900, 200)
	tt.Frame()
	if len(asked) != 1 || strings.Contains(asked[0], "cmd/x.go") || strings.Contains(asked[0], "a/b.go") || !strings.Contains(asked[0], "看看 src/main.go, ui/view.go and ") {
		t.Fatalf("Find read %q", asked)
	}
	for _, w := range []string{"src/main.go", "ui/view.go"} {
		if err := tt.Click(w); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"file:src/main.go", "file:ui/view.go"}; !slices.Equal(opened, want) {
		t.Errorf("opened %q, want %q", opened, want)
	}
}

// What Find would answer otherwise is asked again when FindRev says so, and
// not before.
func TestFindAsksAgain(t *testing.T) {
	var asked []string
	exists := false
	rev := ui.NewSignal(0)
	o := &Options{Find: finder(&asked, func(string) bool { return exists }), FindRev: rev.Get}
	text := ui.NewSignal("see src/main.go")
	opened := 0
	o.OnLink = func(string) bool { opened++; return true }
	tt := ui.NewTester(func() { View(text, o) }, 900, 200)
	tt.Frame()
	tt.Click("src/main.go")
	if opened != 0 {
		t.Fatal("a path nobody knows is a link")
	}
	n := len(asked)
	exists = true
	tt.Frame()
	if len(asked) != n {
		t.Error("asked again though nothing changed")
	}
	rev.Set(1)
	tt.Frame()
	tt.Click("src/main.go")
	if opened != 1 {
		t.Error("the file that turned out to exist is no link")
	}
}
