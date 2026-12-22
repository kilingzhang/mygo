//go:build darwin

package text

import (
	"strings"
	"testing"

	"github.com/ebitengine/purego"
)

// TestCoreTextSystemMonospace: code is drawn in the system's own monospaced
// font, which iOS gives only through UIFont, at every weight.
func TestCoreTextSystemMonospace(t *testing.T) {
	if err := loadCoreText(); err != nil {
		t.Fatal(err)
	}
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreText.framework/CoreText", purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	var postScriptName func(font uintptr) uintptr
	purego.RegisterLibFunc(&postScriptName, lib, "CTFontCopyPostScriptName")
	e := newSystem().engine().(*coreText)
	for _, weight := range []int{400, 500, 700} {
		font := e.systemFont(13, weight, false, true)
		if font == 0 {
			t.Fatalf("weight %d: no font", weight)
		}
		name := goString(postScriptName(font))
		ct.release(font)
		if !strings.Contains(name, "SFMono") && !strings.Contains(name, "SFUIMono") && !strings.Contains(name, "AppleSystemUIFontMonospaced") {
			t.Errorf("weight %d: got %s, not the system's monospaced font", weight, name)
		}
	}
}
