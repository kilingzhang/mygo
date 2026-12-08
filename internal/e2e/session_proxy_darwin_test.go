//go:build darwin && !ios

package e2e

import (
	"bufio"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo"
)

// connectProxy is an HTTP proxy asking for "kong:secret" that answers every
// tunnel's requests itself, so that hosts which don't resolve load through it.
func connectProxy(t *testing.T) (address string, tunnels func() []string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	var hosts []string
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("kong:secret"))
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				br := bufio.NewReader(c)
				for {
					req, err := http.ReadRequest(br)
					if err != nil || req.Method != http.MethodConnect {
						return
					}
					if req.Header.Get("Proxy-Authorization") != want {
						io.WriteString(c, "HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"e2e\"\r\nContent-Length: 0\r\n\r\n")
						continue
					}
					mu.Lock()
					hosts = append(hosts, req.Host)
					mu.Unlock()
					break
				}
				io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n")
				const body = "<!doctype html><title>sessions</title><body>through the proxy</body>"
				for {
					if _, err := http.ReadRequest(br); err != nil {
						return
					}
					resp := &http.Response{
						StatusCode: http.StatusOK, ProtoMajor: 1, ProtoMinor: 1,
						Header:        http.Header{"Content-Type": {"text/html"}},
						ContentLength: int64(len(body)),
						Body:          io.NopCloser(strings.NewReader(body)),
					}
					if resp.Write(c) != nil {
						return
					}
				}
			}()
		}
	}()
	return ln.Addr().String(), func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(hosts)
	}
}

// TestSessionProxy loads a page of a host that doesn't resolve through the
// session's proxy, answering its authentication.
func TestSessionProxy(t *testing.T) {
	address, tunnels := connectProxy(t)
	s := mygo.NewEphemeralSession()
	err := s.SetProxy(&mygo.SessionProxy{Address: address, Username: "kong", Password: "secret"})
	if errors.Is(err, errors.ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	sessionWindow(t, s, "http://proxied.invalid/", "Proxied")
	if got := tunnels(); !slices.Contains(got, "proxied.invalid:80") {
		t.Fatalf("the proxy's tunnels = %q", got)
	}
}
