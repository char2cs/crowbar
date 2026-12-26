package icon

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/response/untrusted"
)

const (
	MaxBytes           = 2 << 20
	oversizeMessage    = "icon must be under 2 MB"
	headerCacheControl = "Cache-Control"
	cacheNoCache       = "no-cache"
	logCloseIcon       = "icons: close the icon"
)

func Serve(
	c *gin.Context,
	path string,
) {
	data, err := readCapped(c.Request.Context(), path)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	Respond(c, data)
}

func Respond(
	c *gin.Context,
	data []byte,
) {
	c.Header(headerCacheControl, cacheNoCache)
	untrusted.Write(c, ContentType(data), data)
}

func readCapped(
	ctx context.Context,
	path string,
) (
	data []byte,
	err error,
) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("icon: stat: %w", err)
	}
	if info.Size() > MaxBytes {
		return nil, fmt.Errorf("icon: %d bytes exceeds the %d byte limit", info.Size(), MaxBytes)
	}
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("icon: open: %w", err)
	}
	defer response.CloseLogged(ctx, logCloseIcon, f)
	data, err = io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("icon: read: %w", err)
	}
	return data, nil
}
