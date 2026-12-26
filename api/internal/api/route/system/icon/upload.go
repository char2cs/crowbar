package icon

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	contentTypeJSON  = "application/json"
	formFieldIcon    = "icon"
	logCloseUpload   = "icons: close the upload"
	msgPathRequired  = "icon path required"
	msgUnreadable    = "could not read icon file"
	msgFieldRequired = "icon field required"
	msgReadError     = "read error"
)

func ReadUpload(
	c *gin.Context,
) (
	data []byte,
	ok bool,
) {
	if strings.HasPrefix(c.ContentType(), contentTypeJSON) {
		return readFromPath(c)
	}
	return readFromMultipart(c)
}

func readFromPath(
	c *gin.Context,
) (
	[]byte,
	bool,
) {
	var body struct {
		Path string `json:"path"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Path == "" {
		response.WriteErr(c, http.StatusBadRequest, msgPathRequired)
		return nil, false
	}
	return readPath(c, body.Path)
}

func readPath(
	c *gin.Context,
	path string,
) (
	[]byte,
	bool,
) {
	info, err := os.Stat(path)
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, msgUnreadable)
		return nil, false
	}
	if info.Size() > MaxBytes {
		response.WriteErr(c, http.StatusBadRequest, oversizeMessage)
		return nil, false
	}
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, msgUnreadable)
		return nil, false
	}
	defer response.CloseLogged(c.Request.Context(), logCloseUpload, f)
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, msgUnreadable)
		return nil, false
	}
	if int64(len(data)) > MaxBytes {
		response.WriteErr(c, http.StatusBadRequest, oversizeMessage)
		return nil, false
	}
	return data, true
}

func readFromMultipart(
	c *gin.Context,
) (
	[]byte,
	bool,
) {
	file, _, err := c.Request.FormFile(formFieldIcon)
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, msgFieldRequired)
		return nil, false
	}
	defer response.CloseLogged(c.Request.Context(), logCloseUpload, file)
	data, err := io.ReadAll(io.LimitReader(file, MaxBytes+1))
	if err != nil {
		response.WriteErr(c, http.StatusInternalServerError, msgReadError)
		return nil, false
	}
	return data, true
}
