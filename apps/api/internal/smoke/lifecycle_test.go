//go:build unix

package smoke_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type logEntry struct {
	Message string `json:"msg"`
	Address string `json:"address"`
}

func TestProcessLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("build and run the API and worker")
	}

	for _, name := range []string{"api", "worker"} {
		t.Run(name, func(t *testing.T) {
			executable := filepath.Join(t.TempDir(), name)
			build := exec.CommandContext(t.Context(), "go", "build", "-o", executable, "./cmd/"+name)
			build.Dir = "../.."
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build %s: %v\n%s", name, err, output)
			}

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, executable)
			cmd.Env = append(cmd.Environ(), "HTTP_ADDR=127.0.0.1:0", "COMMERCE_DEMO=0")
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			stderr, err := cmd.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			})

			logs := json.NewDecoder(stderr)
			entry := readLog(t, logs, name+" started")
			if name == "api" {
				checkLiveAPI(t, ctx, entry.Address)
			}

			if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatalf("send SIGTERM: %v", err)
			}
			readLog(t, logs, name+" stopped")
			if err := logs.Decode(&logEntry{}); !errors.Is(err, io.EOF) {
				t.Errorf("expected end of stderr after shutdown, got %v", err)
			}
			if err := cmd.Wait(); err != nil {
				t.Errorf("exit after SIGTERM: %v", err)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
		})
	}
}

func readLog(t *testing.T, logs *json.Decoder, expected string) logEntry {
	t.Helper()
	var entry logEntry
	if err := logs.Decode(&entry); err != nil {
		t.Fatalf("read log %q: %v", expected, err)
	}
	if entry.Message != expected {
		t.Fatalf("log message = %q, want %q", entry.Message, expected)
	}
	return entry
}

func checkLiveAPI(t *testing.T, ctx context.Context, address string) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+"/healthz", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("live /healthz returned %s", resp.Status)
	}
}
