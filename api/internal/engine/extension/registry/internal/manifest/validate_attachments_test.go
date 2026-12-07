package manifest_test

import (
	"testing"
)

func TestValidateAttachments(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "attachment without mime", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [], open: git.status }]`, key: "contributes.attachment-types[0].mime"},
		{name: "attachment mime without slash", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [png], open: git.status }]`, key: "contributes.attachment-types[0].mime"},
		{name: "attachment without open", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [image/png], open: "" }]`, key: "contributes.attachment-types[0].open"},
		{name: "attachment repeated", old: "views:    []", replacement: `views:    []
  attachment-types: [{ id: a, title: A, icon: x, mime: [image/png], open: git.status }, { id: a, title: B, icon: x, mime: [image/png], open: git.status }]`, key: "contributes.attachment-types"},
	})
}
