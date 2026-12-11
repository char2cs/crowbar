package folder

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
)

func tree(
	reader usecase.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		snapshot, err := reader.Tree(c.Request.Context(), c.Param(spaceParam))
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
