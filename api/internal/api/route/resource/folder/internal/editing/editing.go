package editing

import (
	"context"
	"fmt"
	"math"
	"net/http"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	spaceParam  = "id"
	appendIndex = math.MaxInt32
	folderParam = "fid"
	pathFolder  = "/spaces/:id/folders/:fid"
)

func Register(
	guarded *gin.RouterGroup,
	folders usecase.Usecase,
) {
	guarded.PATCH(pathFolder, patch(folders.Reader, folders.Writer, folders.Arranger))
}

func patch(
	reader reading.Reader,
	writer writing.Writer,
	arranger arrangement.Arranger,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in patchBody
		if err := c.ShouldBindJSON(&in); err != nil || empty(in) {
			response.WriteErr(c, http.StatusBadRequest, "folder patch needs name, parentId or order")
			return
		}
		space, id := c.Param(spaceParam), c.Param(folderParam)
		if err := apply(c.Request.Context(), reader, writer, arranger, space, id, in); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}

func apply(
	ctx context.Context,
	reader reading.Reader,
	writer writing.Writer,
	arranger arrangement.Arranger,
	space string,
	id string,
	in patchBody,
) error {
	if in.Name != nil {
		if err := writer.Rename(ctx, space, id, *in.Name); err != nil {
			return err
		}
	}
	if !moves(in) {
		return nil
	}
	parent, err := parentOf(ctx, reader, space, id, in)
	if err != nil {
		return err
	}
	return arranger.Move(ctx, arrangement.MoveInput{Space: space, ID: id, Parent: parent, Index: indexOf(in.Order)})
}

func empty(
	in patchBody,
) bool {
	return in.Name == nil && in.ParentID == nil && in.Order == nil
}

func moves(
	in patchBody,
) bool {
	return in.ParentID != nil || in.Order != nil
}

func parentOf(
	ctx context.Context,
	reader reading.Reader,
	space string,
	id string,
	in patchBody,
) (
	parent string,
	err error,
) {
	if in.ParentID != nil {
		return *in.ParentID, nil
	}
	snapshot, err := reader.Tree(ctx, space)
	if err != nil {
		return "", err
	}
	for _, shown := range snapshot.Tree.Folders {
		if shown.ID == id {
			return shown.Parent, nil
		}
	}
	return "", fmt.Errorf("folder %s: %w", id, problem.ErrNotFound)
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
