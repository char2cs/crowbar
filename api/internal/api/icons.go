package api

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

type icons struct{}

func (icons) Serve(
	c *gin.Context,
	path string,
) {
	icon.Serve(c, path)
}

func (icons) Remove(
	ctx context.Context,
	path string,
) {
	icon.Remove(ctx, path)
}

func (icons) ReadUpload(
	c *gin.Context,
) (
	data []byte,
	ok bool,
) {
	return icon.ReadUpload(c)
}

func (icons) Validate(
	c *gin.Context,
	data []byte,
) bool {
	return icon.Validate(c, data)
}

func (icons) Store(
	path string,
	data []byte,
) error {
	return icon.Store(path, data)
}

func (icons) IsSingleEmoji(
	s string,
) bool {
	return icon.IsSingleEmoji(s)
}
