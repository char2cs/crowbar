package chunk

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	uploadParam = "uploadId"

	pathUploads  = scope.Thread + "/attachments/uploads"
	pathUpload   = pathUploads + "/:uploadId"
	pathComplete = pathUpload + "/complete"
)

var (
	ErrBeginBodyInvalid    = problem.New(problem.InvalidArgument, "id and fileName required")
	ErrCompleteBodyInvalid = problem.New(problem.InvalidArgument, "fileName required")
	ErrOffsetRequired      = problem.New(problem.InvalidArgument, "offset required")
)

func Register(
	guarded *gin.RouterGroup,
	threads usecase.Usecase,
) {
	guarded.POST(pathUploads, beginUpload(threads.Reads, threads.Uploads))
	guarded.PUT(pathUpload, appendUpload(threads.Reads, threads.Uploads))
	guarded.POST(pathComplete, completeUpload(threads.Reads, threads.Uploads))
	guarded.DELETE(pathUpload, abortUpload(threads.Reads, threads.Attachments))
}
