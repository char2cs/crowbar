package operation

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func retry(
	reader Reader,
	controller Controller,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		op, err := find(ctx, reader, c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		if err := controller.Retry(ctx, op.Space, op.Folder); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}

func find(
	ctx context.Context,
	reader Reader,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	ops, err := reader.List(ctx)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("route/operation: retry %s: %w", id, err)
	}
	for _, candidate := range ops {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return domainoperation.Operation{}, problem.New(problem.NotFound, "operation "+id+" not found")
}
