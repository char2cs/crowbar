package picture

import "github.com/gin-gonic/gin"

type Uploads interface {
	ReadUpload(
		c *gin.Context,
	) (
		data []byte,
		ok bool,
	)
	Validate(
		c *gin.Context,
		data []byte,
	) bool
	Store(
		path string,
		data []byte,
	) error
}
