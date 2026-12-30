package shortcut_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/shortcut"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFrom(t *testing.T) {
	got := shortcut.From(manifest.Shortcut{When: manifest.Visibility{"folder"}, Show: []string{"tabs.openFile"}})

	assert.Equal(t, shortcut.Declaration{When: []string{"folder"}, Show: []string{"tabs.openFile"}}, got)
}
