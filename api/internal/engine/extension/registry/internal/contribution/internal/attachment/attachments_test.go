package attachment_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestTypeFrom(t *testing.T) {
	got := attachment.TypeFrom(manifest.AttachmentType{ID: "pr", Title: "PR", Icon: "i", Mime: []string{"text/x"}, Open: "a.open"})

	assert.Equal(t, attachment.AttachmentType{ID: "pr", Title: "PR", Icon: "i", Mime: []string{"text/x"}, Open: "a.open"}, got)
}

func TestRendererFrom(t *testing.T) {
	got := attachment.RendererFrom(manifest.BlockRenderer{Lang: "diff", Entry: "d.html"})

	assert.Equal(t, attachment.BlockRenderer{Lang: "diff", Entry: "d.html"}, got)
}
