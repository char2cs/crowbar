package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
)

func TestResolve(t *testing.T) {
	commands := []string{"ls -la", "git status"}
	tests := []struct {
		name string
		env  string
		in   catalog.Profile
		want catalog.Resolved
	}{
		{
			name: "zero profile uses env shell and workspace",
			env:  "/bin/zsh",
			want: catalog.Resolved{Shell: "/bin/zsh", CWD: "/workspace"},
		},
		{
			name: "no env shell falls back to sh",
			want: catalog.Resolved{Shell: "/bin/sh", CWD: "/workspace"},
		},
		{
			name: "profile shell overrides env",
			env:  "/bin/zsh",
			in:   catalog.Profile{Shell: "/usr/bin/fish"},
			want: catalog.Resolved{Shell: "/usr/bin/fish", CWD: "/workspace"},
		},
		{
			name: "startup directory overrides workspace",
			env:  "/bin/bash",
			in:   catalog.Profile{StartupDirectory: "/custom/dir"},
			want: catalog.Resolved{Shell: "/bin/bash", CWD: "/custom/dir"},
		},
		{
			name: "startup commands pass through",
			env:  "/bin/bash",
			in:   catalog.Profile{StartupCommands: commands},
			want: catalog.Resolved{Shell: "/bin/bash", CWD: "/workspace", Startup: commands},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SHELL", tt.env)

			got := catalog.Resolve(tt.in, "/workspace")

			assert.Equal(t, tt.want, got)
		})
	}
}
