package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/zewelor/arrtify/internal/cleaner"
)

func TestExecutableHashFailure(t *testing.T) {
	original := executablePath
	t.Cleanup(func() { executablePath = original })
	dir := t.TempDir()
	for _, tc := range []struct{ name, path string }{
		{name: "open", path: filepath.Join(dir, "missing")},
		{name: "read", path: dir},
	} {
		t.Run(tc.name, func(t *testing.T) {
			executablePath = tc.path
			var out, logs bytes.Buffer
			code := run([]string{"--check", "--config", "missing.yml"}, &out, &logs)
			var report cleaner.RunReport
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if code != 1 || report.Status != "failed" || report.Errors != 1 {
				t.Fatalf("exit %d, report %+v", code, report)
			}
			if report.RunID == "" || report.Version != "unknown" || report.Mode != "check" {
				t.Fatalf("unexpected report metadata: %+v", report)
			}
			if bytes.Contains(logs.Bytes(), []byte(dir)) {
				t.Fatal("executable path leaked in logs")
			}

			type logEvent struct {
				Event   string `json:"event"`
				RunID   string `json:"run_id"`
				Version string `json:"app_version"`
				Mode    string `json:"mode"`
			}
			decoder := json.NewDecoder(&logs)
			for _, name := range []string{"run_started", "version_failed", "run_finished"} {
				var got logEvent
				if err := decoder.Decode(&got); err != nil {
					t.Fatalf("decode %s: %v", name, err)
				}
				want := logEvent{Event: name, RunID: report.RunID, Version: report.Version, Mode: report.Mode}
				if got != want {
					t.Errorf("log event %+v, want %+v", got, want)
				}
			}
		})
	}
}
