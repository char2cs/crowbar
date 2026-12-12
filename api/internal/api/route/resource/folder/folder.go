package folder

import (
	"math"

	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
)

const (
	appendIndex = math.MaxInt32

	spaceParam  = "id"
	folderParam = "fid"

	pathTree    = "/spaces/:id/tree"
	pathFolders = "/spaces/:id/folders"
	pathFolder  = "/spaces/:id/folders/:fid"
	pathRetry   = "/spaces/:id/folders/:fid/retry"
	pathIcon    = "/spaces/:id/folders/:fid/icon"
)

func Register(
	guarded *gin.RouterGroup,
	folders usecase.Usecase,
	operations Retrier,
) {
	guarded.GET(pathTree, tree(folders.Reader))
	guarded.POST(pathFolders, create(folders.Writer))
	guarded.PATCH(pathFolder, patch(folders.Reader, folders.Writer, folders.Arranger))
	guarded.DELETE(pathFolder, remove(folders.Arranger))
	guarded.POST(pathRetry, retry(operations))
	guarded.GET(pathIcon, serveIcon(folders.Reader))
}
