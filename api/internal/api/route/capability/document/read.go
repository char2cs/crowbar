package document

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

func readHandler(reader Reader) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Query(pathQuery)
		if !requirePath(c, path) {
			return
		}
		target := targetOf(c.Query(workspaceQuery), path)
		doc, err := reader.Read(c.Request.Context(), target, access.TransportOf(c.Request.Context()))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, documentView{refView: viewOf(doc.Ref), Content: doc.Content, Encoding: doc.Encoding})
	}
}

func viewOf(ref access.Ref) refView {
	return refView{Authority: string(ref.Authority), ThreadID: ref.ThreadID, Path: ref.Path}
}
