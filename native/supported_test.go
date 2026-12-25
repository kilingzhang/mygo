package native

import "testing"

func TestSupportedOn(t *testing.T) {
	for _, c := range []struct {
		goos     string
		langs    []string
		swiftOS  []string
		rustIOS  bool
		packaged bool
		want     bool
	}{
		{"ios", []string{"swift"}, []string{"ios"}, false, true, true},
		{"ios", []string{"swift"}, []string{"macos"}, false, true, false},
		{"ios", []string{"rust"}, nil, true, true, true},
		{"ios", []string{"rust"}, nil, false, true, false},
		{"ios", []string{"swift", "rust"}, []string{"macos"}, true, true, true},
		{"ios", []string{"zig"}, nil, true, true, false},
		{"android", []string{"rust"}, nil, true, true, false},
		{"android", []string{"kotlin"}, nil, false, true, true},
		{"darwin", []string{"rust"}, nil, false, true, true},
		{"darwin", []string{"swift"}, []string{"ios"}, false, true, false},
		{"linux", []string{"swift"}, nil, false, false, true},
		{"linux", []string{"swift"}, nil, false, true, false},
	} {
		if got := supportedOn(c.goos, c.langs, c.swiftOS, c.rustIOS, func() bool { return c.packaged }); got != c.want {
			t.Errorf("supportedOn(%s, %v, %v, rustIOS %v, packaged %v) = %v, want %v", c.goos, c.langs, c.swiftOS, c.rustIOS, c.packaged, got, c.want)
		}
	}
}
