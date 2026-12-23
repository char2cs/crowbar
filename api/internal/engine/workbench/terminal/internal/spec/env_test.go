package spec

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithDefaults(t *testing.T) {
	locale := fallbackLocale(nil, runtime.GOOS)
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "everything missing is added",
			in:   []string{"A=1"},
			want: []string{"A=1", "TERM=xterm-256color", "COLORTERM=truecolor", "LANG=" + locale},
		},
		{
			name: "present keys are kept",
			in:   []string{"TERM=vt100", "COLORTERM=24bit", "LANG=de_DE.UTF-8"},
			want: []string{"TERM=vt100", "COLORTERM=24bit", "LANG=de_DE.UTF-8"},
		},
		{
			name: "any locale variable suppresses the fallback",
			in:   []string{"LC_ALL=fr_FR.UTF-8"},
			want: []string{"LC_ALL=fr_FR.UTF-8", "TERM=xterm-256color", "COLORTERM=truecolor"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, WithDefaults(tt.in)) })
	}
}

func TestPty_ForcesTermAndColorTerm(t *testing.T) {
	t.Setenv("TERM", "dumb")
	t.Setenv("COLORTERM", "none")
	got := Pty()
	assert.Contains(t, got, "TERM=xterm-256color")
	assert.Contains(t, got, "COLORTERM=truecolor")
	assert.NotContains(t, got, "TERM=dumb")
	assert.NotContains(t, got, "COLORTERM=none")
}
