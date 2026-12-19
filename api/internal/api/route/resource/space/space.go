package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/icon"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/write"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/create"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/edit"
	domainicon "github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
	domainremove "github.com/char2cs/crowbar/api/internal/app/usecase/space/remove"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	reader read.Reader,
	creator create.Creator,
	editor edit.Editor,
	icons domainicon.Icons,
	remover domainremove.Remover,
	deletions read.Deletions,
	pictures Pictures,
) {
	guarded.GET(pathSpaces, list(reader))
	guarded.GET(pathSpace, get(reader))
	write.Register(guarded, creator, editor)
	guarded.DELETE(pathSpace, remove(remover, deletions))
	icon.Register(guarded, reader, icons, pictures)
}
