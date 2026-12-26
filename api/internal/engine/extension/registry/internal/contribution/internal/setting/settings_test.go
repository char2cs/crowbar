package setting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFromCopiesTheDeclaredSetting(t *testing.T) {
	got := setting.From(manifest.Setting{Key: "a.k", Section: "s", Title: "T", Description: "d", Type: "boolean", Default: true, Scope: "global"})

	assert.Equal(t, setting.Declaration{Key: "a.k", Section: "s", Title: "T", Description: "d", Type: "boolean", Default: true, Scope: "global"}, got)
}
