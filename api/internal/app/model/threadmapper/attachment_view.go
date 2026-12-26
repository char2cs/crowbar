package threadmapper

import (
	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func AttachmentView(
	stored agent.StoredAttachment,
) promptview.AttachmentView {
	return promptview.AttachmentView{
		Ref:         stored.Ref,
		FileName:    stored.FileName,
		Size:        stored.Size,
		ContentType: stored.ContentType,
	}
}
