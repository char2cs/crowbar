package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/icon"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/write"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	domainicon "github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	domainremove "github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
)

const (
	pathSpaces = "/spaces"
	pathSpace  = "/spaces/:id"
	idParam    = "id"
)

func Register(
	guarded *gin.RouterGroup,
	reader reading.Reader,
	creator creation.Creator,
	editor editing.Editor,
	icons domainicon.Icons,
	remover domainremove.Remover,
	deletions reading.Deletions,
	pictures Pictures,
) {
	guarded.GET(pathSpaces, list(reader))
	guarded.GET(pathSpace, get(reader))
	write.Register(guarded, creator, editor)
	guarded.DELETE(pathSpace, remove(remover, deletions))
	icon.Register(guarded, reader, icons, pictures)
}
