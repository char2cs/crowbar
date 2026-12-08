package search

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	searchPath       = "/search"
	replacePath      = "/search/replace"
	threadParam      = "id"
	queryRequiredMsg = "query is required"
	searchFailedMsg  = "search failed"
)

func Register(
	rg *gin.RouterGroup,
	access searchaccess.Access,
) {
	rg.POST(searchPath, searchHandler(access))
	rg.POST(replacePath, replaceHandler(access))
}

func searchHandler(access searchaccess.Access) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[model.SearchRequestView](c)
		if !ok {
			return
		}
		if req.Query == "" {
			libs.WriteErr(c, http.StatusBadRequest, queryRequiredMsg)
			return
		}
		resp, err := access.Search(c.Request.Context(), threadID(c), req)
		if err != nil {
			failSearch(c, err)
			return
		}
		libs.WriteQueryOK(c, resp)
	}
}

func replaceHandler(access searchaccess.Access) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[model.ReplaceRequestView](c)
		if !ok {
			return
		}
		if err := access.Replace(c.Request.Context(), threadID(c), req); err != nil {
			libs.Fail(c, err)
			return
		}
		c.Status(http.StatusOK)
	}
}

func failSearch(
	c *gin.Context,
	err error,
) {
	if problem.CodeOf(err) != problem.Internal {
		libs.Fail(c, err)
		return
	}
	libs.NoteError(c, err)
	c.JSON(http.StatusInternalServerError, libs.Envelope{Success: false, Error: searchFailedMsg, Code: problem.Internal})
}

func bindRequest[Req any](c *gin.Context) (
	req Req,
	ok bool,
) {
	if err := c.ShouldBindJSON(&req); err != nil {
		libs.WriteErr(c, http.StatusBadRequest, err.Error())
		return req, false
	}
	return req, true
}

func threadID(c *gin.Context) string {
	return c.Param(threadParam)
}
