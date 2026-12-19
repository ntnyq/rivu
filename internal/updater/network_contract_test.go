package updater

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Exercise the actual MyGo request and JSON decoder in a writable app bundle.
// MyGo embeds its feed at build time.
func TestMyGoUpdateNetwork(t *testing.T) {
	var calls atomic.Int32
	var respond atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		respond.Load().(func(http.ResponseWriter, *http.Request))(w, r)
	}))
	defer server.Close()
	name := "check"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	executable := filepath.Join(t.TempDir(), "Rivu.app", "Contents", "MacOS", name)
	feed := server.URL + "/update-windows-amd64.json"
	flags := "-X github.com/egoist/mygo.packageUpdateFeed=" + feed +
		" -X github.com/egoist/mygo.packageUpdateKey=Bq7SOwF0NSwMvjBZQ9ZTGMMQA94AL8FyvLDnbqmtx94=" +
		" -X github.com/egoist/mygo.production=1"
	build := exec.Command("go", "build", "-ldflags", flags, "-o", executable, "./testdata/check")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build updater harness: %v\n%s", err, output)
	}
	manifest := `{"version":"999.0.0","url":"https://example.test/update.tar.gz","size":1,"signature":"test","signature2":"test"}`
	for _, test := range []struct {
		name      string
		first     func(http.ResponseWriter, *http.Request)
		always    bool
		wantCalls int32
		wantState string
		timeout   string
	}{
		{"EOF before headers", func(w http.ResponseWriter, _ *http.Request) {
			connection, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = connection.Close()
			}
		}, false, 2, "available", "5s"},
		{"truncated body", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "1000")
			fmt.Fprint(w, `{"version":`)
		}, false, 2, "available", "5s"},
		{"incomplete JSON without content length", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"version":`)
		}, false, 2, "available", "5s"},
		{"persistent EOF stops after three attempts", func(w http.ResponseWriter, _ *http.Request) {
			connection, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = connection.Close()
			}
		}, true, 3, "failed", "10s"},
		{"persistent truncated body stops after three attempts", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "1000")
			fmt.Fprint(w, `{"version":`)
		}, true, 3, "failed", "5s"},
		{"temporary server failure", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}, false, 2, "available", "5s"},
		{"missing manifest is not retried", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}, true, 1, "failed", "5s"},
		{"invalid JSON is not retried", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "not JSON")
		}, true, 1, "failed", "5s"},
		{"cancellation stops a stalled response", func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}, true, 1, "failed", "100ms"},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls.Store(0)
			respond.Store(func(w http.ResponseWriter, r *http.Request) {
				if calls.Load() == 1 || test.always {
					test.first(w, r)
					return
				}
				fmt.Fprint(w, manifest)
			})
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, executable, filepath.Join(t.TempDir(), "settings.json"), test.timeout)
			command.Env = append(os.Environ(), "APPIMAGE=")
			output, err := command.Output()
			if err != nil && test.wantState != "failed" {
				t.Fatalf("transient update request must recover, got %v\n%s", err, output)
			}
			var snapshot Snapshot
			if err := json.Unmarshal(output, &snapshot); err != nil {
				t.Fatal(err)
			}
			if snapshot.State != test.wantState || calls.Load() != test.wantCalls {
				t.Fatalf("wrong recovery: calls=%d snapshot=%+v", calls.Load(), snapshot)
			}
			if test.wantState == "available" && (snapshot.Version != "999.0.0" || strings.Contains(snapshot.Error, "EOF") || snapshot.LastSuccess.IsZero()) {
				t.Fatal("stale failure after recovery")
			}
			if test.wantState == "failed" && (snapshot.Error == "" || !snapshot.LastSuccess.IsZero()) {
				t.Fatal("failed check recorded as successful")
			}
		})
	}
	t.Run("redirects use the updater's proxy", func(t *testing.T) {
		const feedHost, assetsHost = "feed.example.com", "assets.example.com"
		respond.Store(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+feedHost+"/manifest", http.StatusFound)
		})
		origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Host {
			case feedHost:
				http.Redirect(w, r, "https://"+assetsHost+"/manifest", http.StatusFound)
			case assetsHost:
				fmt.Fprint(w, manifest)
			default:
				t.Errorf("unexpected HTTPS request to %q", r.Host)
				w.WriteHeader(http.StatusBadRequest)
			}
		}))
		defer origin.Close()
		certFile := filepath.Join(t.TempDir(), "update-ca.pem")
		cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: origin.Certificate().Raw})
		if err := os.WriteFile(certFile, cert, 0o600); err != nil {
			t.Fatal(err)
		}
		var proxied atomic.Int32
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodConnect || (r.Host != feedHost+":443" && r.Host != assetsHost+":443") {
				t.Errorf("unexpected proxy request: %s %s", r.Method, r.Host)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			upstream, err := (&net.Dialer{}).DialContext(r.Context(), "tcp", origin.Listener.Addr().String())
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			defer upstream.Close()
			conn, buffered, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			proxied.Add(1)
			_, _ = buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
			if err := buffered.Flush(); err != nil {
				t.Error(err)
				return
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				_, _ = io.Copy(upstream, buffered)
				_ = upstream.Close()
			}()
			_, _ = io.Copy(conn, upstream)
			_ = conn.Close()
			<-done
		}))
		defer proxy.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, executable, filepath.Join(t.TempDir(), "settings.json"), "5s")
		// Windows treats environment variable names as case-insensitive.
		for _, entry := range command.Environ() {
			name, _, _ := strings.Cut(entry, "=")
			switch strings.ToUpper(name) {
			case "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "ALL_PROXY":
				continue
			}
			command.Env = append(command.Env, entry)
		}
		command.Env = append(command.Env, "APPIMAGE=", "RIVU_TEST_UPDATE_CA="+certFile, "HTTPS_PROXY="+proxy.URL)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("update through proxy: %v\n%s", err, output)
		}
		var snapshot Snapshot
		if err := json.Unmarshal(output, &snapshot); err != nil {
			t.Fatal(err)
		}
		if proxied.Load() != 2 || snapshot.State != "available" {
			t.Fatalf("update proxy routing failed: calls=%d snapshot=%+v", proxied.Load(), snapshot)
		}
	})
	t.Run("up-to-date check leaves no installer", func(t *testing.T) {
		respond.Store(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"version":"1.0.0","url":"https://example.test/update.tar.gz","size":1,"signature":"test","signature2":"test"}`)
		})
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, executable, filepath.Join(t.TempDir(), "settings.json"), "5s", "install")
		command.Env = append(os.Environ(), "APPIMAGE=")
		output, err := command.Output()
		if err == nil {
			t.Fatal("install succeeded without an available update")
		}
		var snapshot Snapshot
		if err := json.Unmarshal(output, &snapshot); err != nil {
			t.Fatalf("no-update handling did not return normally: %v, output=%s", err, output)
		}
		if snapshot.State != "upToDate" || snapshot.LastSuccess.IsZero() {
			t.Fatalf("incorrect no-update state: %+v", snapshot)
		}
	})
}
