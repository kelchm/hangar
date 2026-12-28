package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

// TestDownloadsHaveTheirOwnConnections checks that downloads running at the
// same time do not share one HTTP/2 connection, on a server that offers
// HTTP/2, and that the connections are used again for the next files.
func TestDownloadsHaveTheirOwnConnections(t *testing.T) {
	var mu sync.Mutex
	conns := map[string]bool{}
	arrived, all := 0, make(chan struct{})
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		conns[r.Proto+" "+r.RemoteAddr] = true
		round := all
		if arrived++; arrived == downloadConcurrency {
			arrived, all = 0, make(chan struct{})
			close(round)
		}
		mu.Unlock()
		select {
		case <-round: // Every download of the round is running at once.
			_, _ = io.WriteString(w, "weights")
		case <-r.Context().Done():
		}
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)

	// http.DefaultTransport sets up HTTP/2 the first time it is used, and
	// newHTTPClient copies it.
	plain := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(plain.Close)
	resp, err := http.Get(plain.URL)
	require.NoError(t, err)
	_ = resp.Body.Close()

	hc := newHTTPClient()
	hc.Timeout = 10 * time.Second
	hc.Transport.(responseTimeout).next.(*http.Transport).TLSClientConfig.RootCAs = srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	for range 2 {
		var g errgroup.Group
		for range downloadConcurrency {
			g.Go(func() error {
				resp, err := hc.Get(srv.URL)
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				_, err = io.Copy(io.Discard, resp.Body)
				return err
			})
		}
		require.NoError(t, g.Wait())
	}
	require.Len(t, conns, downloadConcurrency)
	for c := range conns {
		require.Contains(t, c, "HTTP/1.1 ")
	}
}
