/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/

package cmd

import (
	"slices"
	"testing"
)

func TestResolveArgs(t *testing.T) {
	tests := []struct {
		exec string
		args []string
		want []string
	}{
		{"/usr/bin/mark-devkit", []string{"kit", "clone"}, []string{"kit", "clone"}},
		{"/usr/bin/mark-devkit", []string{"ego", "sync"}, []string{"ego", "sync"}},
		{"/usr/bin/ego", []string{"sync", "--no-kits"}, []string{"ego", "sync", "--no-kits"}},
		{"/usr/bin/ego", []string{}, []string{"ego"}},
		{"/usr/bin/epro", []string{"show"}, []string{"ego", "profile", "show"}},
		{"/usr/bin/epro", []string{"flavor", "desktop"}, []string{"ego", "profile", "flavor", "desktop"}},
		// The separator is added after the mix-ins command.
		{"/usr/bin/epro", []string{"mix-ins", "-kde", "+gnome"},
			[]string{"ego", "profile", "mix-ins", "--", "-kde", "+gnome"}},
		{"ego", []string{"profile", "mix-in", "-kde"},
			[]string{"ego", "profile", "mix-in", "--", "-kde"}},
		{"mark-devkit", []string{"ego", "--ego-config", "/tmp/e.yml", "p", "mix-ins", "-kde"},
			[]string{"ego", "--ego-config", "/tmp/e.yml", "p", "mix-ins", "--", "-kde"}},
		{"mark-devkit", []string{"e", "profile", "mix-ins"},
			[]string{"e", "profile", "mix-ins", "--"}},
		// The separator is not added twice or with the help flag.
		{"epro", []string{"mix-ins", "--", "-kde"}, []string{"ego", "profile", "mix-ins", "--", "-kde"}},
		{"epro", []string{"mix-ins", "--help"}, []string{"ego", "profile", "mix-ins", "--help"}},
		// Not the mix-ins command of ego profile.
		{"epro", []string{"list", "mix-ins"}, []string{"ego", "profile", "list", "mix-ins"}},
		{"mark-devkit", []string{"profile", "mix-ins", "-kde"}, []string{"profile", "mix-ins", "-kde"}},
	}

	for _, tt := range tests {
		got := ResolveArgs(tt.exec, tt.args)
		if !slices.Equal(got, tt.want) {
			t.Errorf("ResolveArgs(%q, %q) = %q, want %q", tt.exec, tt.args, got, tt.want)
		}
	}
}
