package threadmapper

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func AttachmentView(
	stored agent.StoredAttachment,
) model.ThreadAttachmentView {
	return model.ThreadAttachmentView{
		Ref:         stored.Ref,
		FileName:    stored.FileName,
		Size:        stored.Size,
		ContentType: stored.ContentType,
	}
}
