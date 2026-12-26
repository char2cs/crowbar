package threadmapper_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAttachmentViewMapsTheStoredAttachment(t *testing.T) {
	t.Parallel()

	stored := agent.StoredAttachment{Ref: "r", FileName: "a.txt", Size: 3, ContentType: "text/plain"}

	got := threadmapper.AttachmentView(stored)

	assert.Equal(t, promptview.AttachmentView{Ref: "r", FileName: "a.txt", Size: 3, ContentType: "text/plain"}, got)
}
