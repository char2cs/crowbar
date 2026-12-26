package ext

import (
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	fallbackType  = "application/octet-stream"
	headerNoSniff = "X-Content-Type-Options"
	headerETag    = "ETag"
	noSniffValue  = "nosniff"
	closeFailure  = "close extension ui file"
)

func serveUI(
	files Files,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id, err := extension.NewID(c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		rel := strings.TrimPrefix(c.Param(relParam), "/")
		file, err := files.File(id, rel)
		if err != nil {
			failUI(c, err)
			return
		}
		defer response.CloseLogged(c.Request.Context(), closeFailure, file.Body)
		c.DataFromReader(http.StatusOK, file.Size, contentType(rel), file.Body, map[string]string{
			headerNoSniff: noSniffValue,
			headerETag:    `"` + file.Digest + `"`,
		})
	}
}

func contentType(
	rel string,
) string {
	if declared := mime.TypeByExtension(path.Ext(rel)); declared != "" {
		return declared
	}
	return fallbackType
}

func failUI(
	c *gin.Context,
	err error,
) {
	if problem.CodeOf(err) == problem.Conflict {
		response.WriteErr(c, http.StatusNotFound, problem.Of(err).Message)
		return
	}
	response.Fail(c, err)
}
