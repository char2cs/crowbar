package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/icon"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/write"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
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
	guarded.GET(pathSpace, get(reader))
	write.Register(guarded, creator, editor)
	guarded.DELETE(pathSpace, remove(remover, deletions))
	icon.Register(guarded, reader, icons, pictures)
}
