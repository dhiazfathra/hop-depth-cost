// Parity against planted truth: every arm must return byte-identical content to
// the monolith for the same key set. Runs against the live compose stack, which
// scripts/run.sh has up; skipped when the stack is not reachable so that a bare
// `go test ./...` still works.
package bench

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

var arms = []struct {
	name, query string
	port        int
}{
	{"serial1", "hops=1", 18082},
	{"serial3", "hops=3", 18082},
	{"serial5", "hops=5", 18082},
	{"fanout3", "width=3", 18083},
	{"fanout5", "width=5", 18083},
	{"bff", "width=3&hops=2", 18084},
}

func body(t *testing.T, url string) []byte {
	t.Helper()
	resp, err := http.Get(url) //nolint:gosec,noctx // fixed local benchmark stack
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %s", url, resp.Status)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}
	return b
}

func TestArmsMatchMonolith(t *testing.T) {
	cl := &http.Client{Timeout: 2 * time.Second}
	if _, err := cl.Get("http://127.0.0.1:18081/healthz"); err != nil { //nolint:noctx // liveness probe
		t.Skip("compose stack not up; run `make bench` or `docker compose up -d`")
	}
	for _, limit := range []int{4, 200, 4000} {
		want := body(t, fmt.Sprintf("http://127.0.0.1:18081/composed?user=1&limit=%d", limit))
		for _, a := range arms {
			for _, tr := range []string{"http", "grpc"} {
				name := fmt.Sprintf("%s/%s/limit=%d", a.name, tr, limit)
				t.Run(name, func(t *testing.T) {
					url := fmt.Sprintf("http://127.0.0.1:%d/composed?user=1&limit=%d&%s&t=%s",
						a.port, limit, a.query, tr)
					if got := body(t, url); !bytes.Equal(got, want) {
						t.Fatalf("%s: %d bytes, monolith %d bytes", name, len(got), len(want))
					}
				})
			}
		}
	}
}
