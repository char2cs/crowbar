package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func FailLive(
	c *gin.Context,
	err error,
) {
	if c.Request.Context().Err() != nil {
		return
	}
	Fail(c, err)
}

func Fail(
	c *gin.Context,
	err error,
) {
	p := problem.Of(err)
	status := p.Code.Status()
	if status >= http.StatusInternalServerError {
		NoteError(c, err)
	}
	c.JSON(
		status,
		Envelope{
			Success: false,
			Error:   p.Message,
			Code:    p.Code,
			Data:    problem.DataOf(err),
		},
	)
}

func WriteErr(
	c *gin.Context,
	status int,
	message string,
) {
	noteFailure(c, status, message)
	c.JSON(
		status,
		Envelope{
			Success: false,
			Error:   message,
			Code:    problem.CategoryFor(status),
		},
	)
}

func NoteError(
	c *gin.Context,
	err error,
) {
	c.Errors = append(c.Errors, &gin.Error{Err: err, Type: gin.ErrorTypePrivate})
}

func noteFailure(
	c *gin.Context,
	status int,
	message string,
) {
	if status >= http.StatusInternalServerError {
		NoteError(c, errors.New(message))
	}
}
