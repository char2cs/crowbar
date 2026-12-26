package attachment

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/attachment/chunk"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	fileParam = "file"

	pathAttachments = scope.Thread + "/attachments"
	pathAttachment  = pathAttachments + "/:file"
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathAttachments, upload(threads.Reads, threads.Attachments))
	guarded.GET(pathAttachment, attachment(threads.Reads, threads.Attachments))
	guarded.HEAD(pathAttachment, attachment(threads.Reads, threads.Attachments))
	chunk.Register(guarded, threads)
}
