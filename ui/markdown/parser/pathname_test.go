package parser

import (
	"strings"
	"testing"
)

func TestPathNames(t *testing.T) {
	text := func(src string, ext Extensions) string {
		d := New(ext)
		d.Set(src)
		var b strings.Builder
		for i := 1; i < d.Len(); i++ {
			b.WriteString(PlainText(d.Inlines(i)))
		}
		return b.String()
	}
	// Names keep their underscores.
	for _, src := range []string{
		"src/__init__.py",
		"看 pkg/__tests__/app.js 里",
		"__init__.py",
		"~/_drafts_/a.md",
		"/srv/__main__",
	} {
		if got := text(src, Default|ExtPathNames); got != src {
			t.Errorf("%q reads %q", src, got)
		}
	}
	// Emphasis stays emphasis.
	for src, want := range map[string]string{
		"_and/or_":            "and/or",
		"_see docs/a.md_":     "see docs/a.md",
		"_docs/a.md_":         "docs/a.md",
		"__bold__ and _a.md_": "bold and a.md",
		"_this_.":             "this.",
		"**src/a.go**":        "src/a.go",
	} {
		if got := text(src, Default|ExtPathNames); got != want {
			t.Errorf("%q reads %q, not %q", src, got, want)
		}
	}
	// Without the extension, CommonMark's reading.
	if got := text("src/__init__.py", Default); got != "src/init.py" {
		t.Errorf("without the extension: %q", got)
	}
}

// A name half written shows as written, its underscores not closed for it.
func TestPathNamesStreaming(t *testing.T) {
	d := New(Default | ExtPathNames)
	d.SetStreaming(true)
	for _, src := range []string{"see src/__", "see src/__ini", "see src/__init", "see src/__init__", "see src/__init__.py"} {
		d.Set(src)
		got := PlainText(d.Inlines(1))
		if want := strings.TrimRight(src, "_"); got != src && got != want {
			t.Errorf("%q reads %q", src, got)
		}
	}
}

// A long run of names and underscores takes linear time.
func TestPathNamesLinear(t *testing.T) {
	d := New(Default | ExtPathNames)
	d.Set(strings.Repeat("a/_b_", 20000))
	d.Inlines(1)
}
