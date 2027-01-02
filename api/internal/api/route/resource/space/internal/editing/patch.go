package editing

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	spaceediting "github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func patch(
	editor spaceediting.Editor,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in patchBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, problem.New(problem.InvalidArgument, err.Error()))
			return
		}
		if in == (patchBody{}) {
			response.Fail(c, problem.New(problem.InvalidArgument, "order, name or theme is required"))
			return
		}
		if err := apply(c, editor, in); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

func apply(
	c *gin.Context,
	editor spaceediting.Editor,
	in patchBody,
) error {
	ctx := c.Request.Context()
	id := c.Param(idParam)
	if in.Name != nil {
		if _, err := editor.Rename(ctx, id, *in.Name); err != nil {
			return err
		}
	}
	if in.Order != nil {
		if _, err := editor.Reorder(ctx, id, *in.Order); err != nil {
			return err
		}
	}
	return applyTheme(c, editor, in)
}

func applyTheme(
	c *gin.Context,
	editor spaceediting.Editor,
	in patchBody,
) error {
	ctx := c.Request.Context()
	id := c.Param(idParam)
	if in.Theme != nil {
		if _, err := editor.SetTheme(ctx, id, *in.Theme); err != nil {
			return err
		}
	}
	if in.OfferedTheme != nil {
		if _, err := editor.OfferTheme(ctx, id, *in.OfferedTheme); err != nil {
			return err
		}
	}
	return nil
}
