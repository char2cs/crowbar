package picture

import (
	"context"

	"github.com/gin-gonic/gin"
)

type Files interface {
	Serve(
		c *gin.Context,
		path string,
	)
	Remove(
		ctx context.Context,
		path string,
	)
}
