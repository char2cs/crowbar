package terminal

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

type createRequest struct {
	ProfileID string `json:"profileId"`
}

func bindCreate(
	c *gin.Context,
) (
	req createRequest,
	ok bool,
) {
	err := c.ShouldBindJSON(&req)
	malformed := err != nil && !errors.Is(err, io.EOF)
	if malformed {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return req, false
	}
	return req, true
}
