package thread

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	uploadParam = "uploadId"
	fileParam   = "file"

	pathAttachments = pathThread + "/attachments"
	pathUploads     = pathAttachments + "/uploads"
	pathUpload      = pathUploads + "/:uploadId"
	pathComplete    = pathUpload + "/complete"
	pathAttachment  = pathAttachments + "/:file"
)

func registerAttachments(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathAttachments, upload(threads.Reads, threads.Attachments))
	guarded.POST(pathUploads, beginUpload(threads.Reads, threads.Uploads))
	guarded.PUT(pathUpload, appendUpload(threads.Reads, threads.Uploads))
	guarded.POST(pathComplete, completeUpload(threads.Reads, threads.Uploads))
	guarded.DELETE(pathUpload, abortUpload(threads.Reads, threads.Attachments))
	guarded.GET(pathAttachment, attachment(threads.Reads, threads.Attachments))
	guarded.HEAD(pathAttachment, attachment(threads.Reads, threads.Attachments))
}
