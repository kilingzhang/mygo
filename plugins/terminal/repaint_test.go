package terminal

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestOutputPaintsTheTerminalAlone checks that what a program prints shows at
// once without building the window each time, which builds soon after for what
// only a build tells, and that it builds for each while somebody types.
func TestOutputPaintsTheTerminalAlone(t *testing.T) {
	if err := Load(); err != nil {
		t.Skip(err)
	}
	term, err := New(Options{Conn: newPipe()})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		View(c, term).Fill()
	}, 600, 300)
	tt.Frame()
	blank := append([]byte(nil), tt.Image().Pix...)

	built := builds
	for i := range 20 {
		term.write([]byte(fmt.Sprintf("line %d\r\n", i)))
		tt.Advance(time.Second / 60)
	}
	if got := builds - built; got > 1 {
		t.Errorf("20 pieces of output built the window %d times", got)
	}
	shown := append([]byte(nil), tt.Image().Pix...)
	if string(shown) == string(blank) {
		t.Error("the output does not show")
	}
	tt.Frame()
	if string(tt.Image().Pix) != string(shown) {
		t.Error("painted alone, the terminal looks otherwise than the window built anew")
	}

	built = builds
	for deadline := time.Now().Add(5 * time.Second); builds == built; {
		if time.Now().After(deadline) {
			t.Fatal("the window never built after the output")
		}
		time.Sleep(20 * time.Millisecond)
		tt.Advance(time.Second / 60)
	}

	term.Send([]byte("x"))
	built = builds
	for i := range 5 {
		term.write([]byte(fmt.Sprintf("echo %d\r\n", i)))
		tt.Advance(time.Second / 60)
	}
	if got := builds - built; got < 5 {
		t.Errorf("5 echoes of what is typed built the window %d times, want each", got)
	}
}
