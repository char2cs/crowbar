package space

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
	pathIcon   = "/spaces/:id/icon"
	pathEmoji  = "/spaces/:id/icon/emoji"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	reader usecase.Reader,
	creator usecase.Creator,
	editor usecase.Editor,
	icons usecase.Icons,
	remover usecase.Remover,
	deletions usecase.Deletions,
	pictures Pictures,
) {
	guarded.GET(pathSpaces, list(reader))
	guarded.POST(pathSpaces, create(creator))
	guarded.GET(pathSpace, get(reader))
	guarded.PATCH(pathSpace, patch(editor))
	guarded.DELETE(pathSpace, remove(remover, deletions))
	guarded.GET(pathIcon, serveIcon(reader, pictures))
	guarded.PUT(pathIcon, putIcon(reader, icons, pictures))
	guarded.DELETE(pathIcon, deleteIcon(reader, icons, pictures))
	guarded.PUT(pathEmoji, putEmoji(reader, icons, pictures))
}
