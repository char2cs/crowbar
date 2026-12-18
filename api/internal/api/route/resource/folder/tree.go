package folder

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
)

func tree(
	reader read.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx, end := readonce.Begin(c.Request.Context())
		defer end()
		snapshot, err := reader.Tree(ctx, c.Param(spaceParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, treeBody{
			TreeView: snapshot.Tree,
			Rev:      snapshot.Rev,
			Offsets: offsetsBody{
				Folders: snapshot.Offsets.Folders,
				Threads: snapshot.Offsets.Threads,
			},
		})
	}
}
