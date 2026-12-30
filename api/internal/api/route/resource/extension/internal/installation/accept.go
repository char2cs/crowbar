package installation

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func accept(
	installs extensioninstall.Installs,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(idParam)
		reviewed, err := reviewedIn(c)
		if err != nil {
			response.Fail(c, err)
			return
		}
		if _, err := installs.Accept(c.Request.Context(), id, paired.ClientID(c.Request.Context()), reviewed); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}

func reviewedIn(
	c *gin.Context,
) (
	reviewed string,
	err error,
) {
	body := reviewBody{}
	err = c.ShouldBindJSON(&body)
	if errors.Is(err, io.EOF) {
		return "", nil
	}
	if err != nil {
		return "", problem.New(problem.InvalidArgument, "body must be {reviewed}")
	}
	return body.Reviewed, nil
}
