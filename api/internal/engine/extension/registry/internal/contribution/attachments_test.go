package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestAttachmentsAndRenderers(t *testing.T) {
	got, _ := read(t, edit{old: views, replacement: views + `
  attachment-types: [{ id: image, title: Image, icon: image, mime: [image/png, image/jpeg], open: git.status }]
  block-renderers: [{ lang: diff, entry: ui/index.html#diff }]`})
	declared := got.Entry.Contributions

	assert.Equal(t, []contribution.AttachmentType{{
		ID: "image", Title: "Image", Icon: "image", Mime: []string{"image/png", "image/jpeg"}, Open: "git.status",
	}}, declared.AttachmentTypes)
	assert.Equal(t, []contribution.BlockRenderer{{Lang: "diff", Entry: "ui/index.html#diff"}}, declared.BlockRenderers)
}
