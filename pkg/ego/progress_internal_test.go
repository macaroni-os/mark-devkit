/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"testing"
)

func TestBarReporterPhases(t *testing.T) {
	r := &barReporter{kit: &EgoKit{Name: "core-kit"}, stop: make(chan struct{})}

	steps := []struct {
		data    string
		current int64
		text    string
	}{
		{"Enumerating objects: 120, done.\n", 0, "Enumerating objects: 120, done."},
		// Partial message: the bar is updated only with \r or \n.
		{"Counting objects:  50% (", 0, "Enumerating objects: 120, done."},
		{"60/120)\r", 12, "Counting objects:  50% (60/120)"},
		{"Counting objects: 100% (120/120), done.\nCompressing objects:  50% (10/20)\r", 30,
			"Compressing objects:  50% (10/20)"},
		// The percentage doesn't go back.
		{"Counting objects:  10% (12/120)\r", 30, "Counting objects:  10% (12/120)"},
		{"remote: Total 120 (delta 4), reused 0 (delta 0), pack-reused 0\n", 90, "indexing..."},
	}
	for i, s := range steps {
		r.Write([]byte(s.data))
		if r.current != s.current || r.text != s.text {
			t.Errorf("step %d: got (%d, %q), want (%d, %q)", i, r.current, r.text, s.current, s.text)
		}
	}
	if !r.fetched {
		t.Errorf("fetched not set")
	}
}

func TestTruncateAndFormatBytes(t *testing.T) {
	if got := truncate("Compressing objects", 10); got != "Compres..." {
		t.Errorf("truncate: %q", got)
	}
	if got := truncate("core-kit", 10); got != "core-kit" {
		t.Errorf("truncate: %q", got)
	}
	if got := formatBytes(512); got != "512 B" {
		t.Errorf("formatBytes: %q", got)
	}
	if got := formatBytes(3 * 1024 * 1024 / 2); got != "1.5 MiB" {
		t.Errorf("formatBytes: %q", got)
	}
}
