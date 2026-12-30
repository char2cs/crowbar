package document

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/document/internal/view"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

func readHandler(reader Reader) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Query(pathQuery)
		if !requirePath(c, path) {
			return
		}
		target := targetOf(c.Query(workspaceQuery), c.Query(spaceQuery), c.Query(folderQuery), path)
		doc, err := reader.Read(c.Request.Context(), target, documentview.TransportOf(c.Request.Context()))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, view.Document{Ref: view.Of(doc.Ref), Content: doc.Content, Encoding: doc.Encoding, Version: doc.Version})
	}
}
