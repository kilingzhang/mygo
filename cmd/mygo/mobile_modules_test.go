package main

import "testing"

func TestModuleLangIOS(t *testing.T) {
	const (
		swiftIOS   = "// swift-tools-version: 6.0\nlet package = Package(name: \"M\", platforms: [.iOS(.v17)])\n"
		swiftMacOS = "// swift-tools-version: 6.0\nlet package = Package(name: \"M\", platforms: [.macOS(.v13)])\n"
		rustIOS    = "[package]\nname = \"m\"\n\n[package.metadata.mygo]\nios = true\n"
		rustOnly   = "[package]\nname = \"m\"\n"
	)
	for _, c := range []struct {
		name        string
		files       map[string]string
		lang, want  string
		wantDarwin  string
		wantAndroid string
	}{
		{"swift for iOS first", map[string]string{"swift/Package.swift": swiftIOS, "rust/Cargo.toml": rustIOS}, "", "swift", "rust", ""},
		{"rust that asks for iOS", map[string]string{"swift/Package.swift": swiftMacOS, "rust/Cargo.toml": rustIOS}, "", "rust", "swift", ""},
		{"rust that does not", map[string]string{"rust/Cargo.toml": rustOnly}, "", "", "rust", ""},
		{"rust picked", map[string]string{"swift/Package.swift": swiftIOS, "rust/Cargo.toml": rustIOS}, "rust", "rust", "rust", ""},
		{"zig picked", map[string]string{"zig/build.zig": "", "rust/Cargo.toml": rustIOS}, "zig", "", "zig", ""},
	} {
		dir := t.TempDir()
		writeFiles(t, dir, c.files)
		if got := moduleLang(dir, "ios", c.lang); got != c.want {
			t.Errorf("%s: on iOS %q, want %q", c.name, got, c.want)
		}
		if got := moduleLang(dir, "darwin", c.lang); got != c.wantDarwin {
			t.Errorf("%s: on macOS %q, want %q", c.name, got, c.wantDarwin)
		}
		if got := moduleLang(dir, "android", c.lang); got != c.wantAndroid {
			t.Errorf("%s: on Android %q, want %q", c.name, got, c.wantAndroid)
		}
	}
}
