package create

import (
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/write"
)

const (
	spaceParam  = "id"
	appendIndex = math.MaxInt32
	pathFolders = "/spaces/:id/folders"
)

func Register(
	guarded *gin.RouterGroup,
	folders usecase.Usecase,
) {
	guarded.POST(pathFolders, create(folders.Writer))
}

func create(
	writer write.Writer,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in createBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		created, err := writer.Create(c.Request.Context(), write.CreateInput{
			Space:  c.Param(spaceParam),
			ID:     in.ID,
			Parent: in.ParentID,
			Label:  in.Name,
			Index:  indexOf(in.Order),
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, created)
	}
}

func indexOf(
	order *int,
) (
	index int,
) {
	if order == nil {
		return appendIndex
	}
	return *order
}
