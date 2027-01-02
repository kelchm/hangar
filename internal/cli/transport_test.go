package cli

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/hangar-hub/hangar/internal/model"
)

// TestDownloadsHaveTheirOwnConnections checks that concurrent downloads use
// distinct HTTP/1.1 connections against a server that offers HTTP/2, and
// reuse those connections for subsequent files.
func TestDownloadsHaveTheirOwnConnections(t *testing.T) {
	var mu sync.Mutex
	conns := map[string]bool{}
	arrived, all := 0, make(chan struct{})
	bodies := make(map[string][]byte, 2*downloadConcurrency)
	files := make([]wantFile, 0, 2*downloadConcurrency)
	for i := range 2 * downloadConcurrency {
		name := fmt.Sprintf("shard-%02d.safetensors", i)
		body := []byte(fmt.Sprintf("weights-%02d", i))
		sum := sha256.Sum256(body)
		bodies[name] = body
		files = append(files, wantFile{
			Path: name,
			Size: int64(len(body)),
			ETag: hex.EncodeToString(sum[:]),
			LFS:  true,
		})
	}

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := bodies[filepath.Base(r.URL.Path)]
		if !ok {
			http.NotFound(w, r)
			return
		}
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
			_, _ = w.Write(body)
		case <-r.Context().Done():
		}
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)

	hc := newHTTPClient()
	hc.Timeout = 10 * time.Second
	tr := hc.Transport.(responseTimeout).next.(*http.Transport)
	t.Cleanup(tr.CloseIdleConnections)
	if tr.TLSClientConfig == nil {
		tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	tr.TLSClientConfig.RootCAs = srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs

	base, err := url.Parse(srv.URL)
	require.NoError(t, err)
	c, err := newClient(base, "", "test", hc)
	require.NoError(t, err)
	d := &downloader{
		c:      c,
		id:     model.RepoID{Type: model.RepoTypeModel, Namespace: "acme", Name: "sharded"},
		commit: strings.Repeat("a", 40),
		dir:    t.TempDir(),
		prog:   newProgress(io.Discard, "Downloading", 0, true),
	}
	got, err := d.fetchAll(t.Context(), files)
	require.NoError(t, err)
	require.Len(t, got, len(files))

	mu.Lock()
	gotConns := make([]string, 0, len(conns))
	for conn := range conns {
		gotConns = append(gotConns, conn)
	}
	mu.Unlock()
	require.Len(t, gotConns, downloadConcurrency)
	for _, conn := range gotConns {
		require.Contains(t, conn, "HTTP/1.1 ")
	}
}
