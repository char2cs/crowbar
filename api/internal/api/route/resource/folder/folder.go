package folder

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder/internal/creation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder/internal/editing"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/folder/internal/tree"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
)

const (
	spaceParam  = "id"
	folderParam = "fid"

	pathFolder = "/spaces/:id/folders/:fid"
	pathRetry  = "/spaces/:id/folders/:fid/retry"
	pathIcon   = "/spaces/:id/folders/:fid/icon"
)

func Register(
	guarded *gin.RouterGroup,
	folders usecase.Usecase,
	operations Retrier,
) {
	tree.Register(guarded, folders)
	creation.Register(guarded, folders)
	editing.Register(guarded, folders)
	guarded.DELETE(pathFolder, remove(folders.Arranger))
	guarded.POST(pathRetry, retry(operations))
	guarded.GET(pathIcon, serveIcon(folders.Reader))
}
