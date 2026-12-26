package modal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/modal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFromCopiesTheDeclaredModal(t *testing.T) {
	got := modal.From(manifest.Modal{ID: "m", Title: "M", Entry: "m.html", Size: "small", Params: []string{"folder"}})

	assert.Equal(t, modal.Declaration{ID: "m", Title: "M", Entry: "m.html", Size: "small", Params: []string{"folder"}}, got)
}
