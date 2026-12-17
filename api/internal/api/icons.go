package api

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

type icons struct {
	serve func(
		c *gin.Context,
		path string,
	)
	remove func(
		ctx context.Context,
		path string,
	)
	readUpload func(
		c *gin.Context,
	) (
		data []byte,
		ok bool,
	)
	validate func(
		c *gin.Context,
		data []byte,
	) bool
	store func(
		path string,
		data []byte,
	) error
	isSingleEmoji func(
		s string,
	) bool
}

func newIcons() icons {
	return icons{
		serve:         icon.Serve,
		remove:        icon.Remove,
		readUpload:    icon.ReadUpload,
		validate:      icon.Validate,
		store:         icon.Store,
		isSingleEmoji: icon.IsSingleEmoji,
	}
}

func (i icons) Serve(
	c *gin.Context,
	path string,
) {
	i.serve(c, path)
}

func (i icons) Remove(
	ctx context.Context,
	path string,
) {
	i.remove(ctx, path)
}

func (i icons) ReadUpload(
	c *gin.Context,
) (
	data []byte,
	ok bool,
) {
	return i.readUpload(c)
}

func (i icons) Validate(
	c *gin.Context,
	data []byte,
) bool {
	return i.validate(c, data)
}

func (i icons) Store(
	path string,
	data []byte,
) error {
	return i.store(path, data)
}

func (i icons) IsSingleEmoji(
	s string,
) bool {
	return i.isSingleEmoji(s)
}
