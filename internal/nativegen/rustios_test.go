package nativegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeCargo(t *testing.T, cargo string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "rust"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rust", "Cargo.toml"), []byte(cargo), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRustIOS(t *testing.T) {
	for _, c := range []struct {
		cargo string
		want  bool
	}{
		{"[package]\nname = \"x\"\n\n[package.metadata.mygo]\nios = true\n", true},
		{"[package.metadata.mygo] # phones\nios=true # the iPhone\n\n[lib]\ncrate-type = [\"cdylib\"]\n", true},
		{"[package]\nname = \"x\"\n", false},
		{"[package.metadata.mygo]\nios = false\n", false},
		// ios under another table is not the crate asking.
		{"[package.metadata.mygo]\n\n[features]\nios = true\n", false},
		{"[package.metadata.other]\nios = true\n", false},
	} {
		if got := RustIOS(writeCargo(t, c.cargo)); got != c.want {
			t.Errorf("RustIOS of\n%s= %v, want %v", c.cargo, got, c.want)
		}
	}
	if RustIOS(t.TempDir()) {
		t.Error("RustIOS of a module with no crate")
	}
}

// TestGenerateRustIOS checks that the generated Go tells the runtime a
// crate runs on iOS only when the crate asks, and leaves other modules'
// generated files as they were.
func TestGenerateRustIOS(t *testing.T) {
	m, err := Load(example)
	if err != nil {
		t.Fatal(err)
	}
	m.Dir = writeCargo(t, "[package.metadata.mygo]\nios = true\n")
	src, err := GenerateGo(m, []string{"rust"}, SwiftPlatforms{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "RustIOS: true") {
		t.Errorf("the Go does not say its Rust runs on iOS:\n%s", src)
	}
	src, err = GenerateGo(m, []string{"swift"}, SwiftPlatforms{OS: []string{"macos"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "RustIOS") {
		t.Errorf("the Go of a module without Rust names RustIOS:\n%s", src)
	}
}
