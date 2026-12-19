package space

import (
	"github.com/gin-gonic/gin"

	spacecreate "github.com/char2cs/crowbar/api/internal/app/usecase/space/create"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
	spaceremove "github.com/char2cs/crowbar/api/internal/app/usecase/space/remove"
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
	reader read.Reader,
	creator spacecreate.Creator,
	editor edit.Editor,
	icons icon.Icons,
	remover spaceremove.Remover,
	deletions read.Deletions,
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
