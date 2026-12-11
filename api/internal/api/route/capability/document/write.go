package document

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

func writeHandler(writer Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body writeBody
		if err := c.ShouldBindJSON(&body); err != nil {
			libs.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if !requirePath(c, body.Path) {
			return
		}
		target := targetOf(body.ThreadID, body.Path)
		ref, err := writer.Write(c.Request.Context(), target, body.Content, body.Encoding, access.TransportOf(c.Request.Context()))
		if err != nil {
			libs.Fail(c, err)
			return
		}
		libs.WriteQueryOK(c, viewOf(ref))
	}
}
