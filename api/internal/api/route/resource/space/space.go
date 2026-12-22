package space

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/creation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/editing"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/icon"
	domaincreation "github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	domainediting "github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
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
	creator domaincreation.Creator,
	editor domainediting.Editor,
	icons domainicon.Icon,
	remover domainremove.Remover,
	deletions reading.Deletions,
	pictures Pictures,
) {
	guarded.GET(pathSpaces, list(reader))
	guarded.GET(pathSpace, get(reader))
	creation.Register(guarded, creator)
	editing.Register(guarded, editor)
	guarded.DELETE(pathSpace, remove(remover, deletions))
	icon.Register(guarded, reader, icons, pictures)
}
