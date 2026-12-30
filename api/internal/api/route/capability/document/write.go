package document

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/document/internal/view"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

func writeHandler(writer Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body writeBody
		if err := c.ShouldBindJSON(&body); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if !requirePath(c, body.Path) {
			return
		}
		target := targetOf(body.ThreadID, body.SpaceID, body.FolderID, body.Path)
		change := documentview.Change{Content: body.Content, Encoding: body.Encoding, BaseVersion: body.BaseVersion}
		written, err := writer.Write(c.Request.Context(), target, change, documentview.TransportOf(c.Request.Context()))
		if err != nil {
			response.FailLive(c, err)
			return
		}
		response.WriteQueryOK(c, view.Written{Ref: view.Of(written.Ref), Version: written.Version})
	}
}
