package attribute

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
)

func selection(
	reads read.Read,
	edits edit.Edit,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		var in struct {
			Model  string `json:"model"`
			Effort string `json:"effort"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if err := edits.SetSelection(c.Request.Context(), c.Param(scope.ThreadParam), in.Model, in.Effort); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}
