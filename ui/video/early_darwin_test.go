package video

import (
	_ "embed"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// slow.mp4 is 10 s of H.264 at 30 fps, 160×120, and AAC, its index first.
//
//go:embed testdata/slow.mp4
var slowMP4 []byte

// TestPlaysWhatIsThere checks that a video plays what loaded of it while the
// rest does not come: AVPlayer on its own waits for all of it.
func TestPlaysWhatIsThere(t *testing.T) {
	over := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		size := len(slowMP4)
		there := size * 2 / 3
		from, to := 0, size-1
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &from, &to); err == nil || from > 0 {
			to = min(to, size-1)
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, to, size))
		w.Header().Set("Content-Length", fmt.Sprint(to-from+1))
		w.WriteHeader(http.StatusPartialContent)
		if from < there {
			_, _ = w.Write(slowMP4[from:min(there, to+1)])
			w.(http.Flusher).Flush()
		}
		if to >= there {
			select {
			case <-over:
			case <-r.Context().Done():
			}
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(over) })
	p, tt, _ := played(t, func() (*ui.VideoPlayer, error) { return OpenURL(srv.URL + "/slow.mp4") })
	p.Play()
	wait.Until(t, "three seconds of it", func() bool {
		tt.Frame()
		checkErr(t, p)
		return p.Position() > 3*time.Second
	})
}
