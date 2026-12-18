package enabled_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestWatchIgnore(t *testing.T) {
	watcher := contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Events: contribution.Events{Subscribe: []string{event.FsChanged.String()}, WatchIgnore: []string{".git/objects/**", ".git/logs/**"}},
	}}
	quiet := contribution.Entry{ID: "quiet", Contributions: contribution.Set{
		Events: contribution.Events{WatchIgnore: []string{"tmp/**"}},
	}}
	tests := []struct {
		name       string
		owner      string
		globs      []string
		subscribed bool
	}{
		{"an owner subscribed to fs.changed", "alpha", []string{".git/objects/**", ".git/logs/**"}, true},
		{"an owner not subscribed to fs.changed", "quiet", []string{"tmp/**"}, false},
		{"an unknown owner", "other", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			globs, subscribed := enabling(t, watcher, quiet).WatchIgnore(tt.owner)

			assert.Equal(t, tt.globs, globs)
			assert.Equal(t, tt.subscribed, subscribed)
		})
	}
}
