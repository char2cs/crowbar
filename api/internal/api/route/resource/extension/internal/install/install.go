package install

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	pathExtensions = "/extensions"
	pathExtension  = "/extensions/:id"
	idParam        = "id"
)

func Register(
	guarded *gin.RouterGroup,
	installs usecase.Installs,
) {
	guarded.POST(pathExtensions, install(installs))
	guarded.DELETE(pathExtension, uninstall(installs))
}

func install(
	installs usecase.Installs,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in installBody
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
