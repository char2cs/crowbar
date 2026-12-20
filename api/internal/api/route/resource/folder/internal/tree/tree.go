package tree

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
)

const (
	spaceParam = "id"
	pathTree   = "/spaces/:id/tree"
)

func Register(
	guarded *gin.RouterGroup,
	folders usecase.Usecase,
) {
	guarded.GET(pathTree, tree(folders.Reader))
}

func tree(
	reader reading.Reader,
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
