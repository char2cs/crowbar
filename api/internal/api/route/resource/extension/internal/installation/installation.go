package installation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	pathExtensions = "/extensions"
	pathExtension  = "/extensions/:id"
	pathAccept     = "/extensions/:id/accept"
	idParam        = "id"
)

func Register(
	guarded *gin.RouterGroup,
	installs extensioninstall.Installs,
) {
	guarded.POST(pathExtensions, install(installs))
	guarded.POST(pathAccept, accept(installs))
	guarded.DELETE(pathExtension, uninstall(installs))
}

func install(
	installs extensioninstall.Installs,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in installationBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, problem.New(problem.InvalidArgument, "install body must be {path}"))
			return
		}
		view, err := installs.Install(c.Request.Context(), in.Path)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, view)
	}
}
