package space

import (
	"context"
	"fmt"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	spaceremove "github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const spaceDeleteKind domainoperation.Kind = "space.delete"

func remove(
	remover spaceremove.Remover,
	deletions reading.Deletions,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		id := c.Param(idParam)
		if err := remover.Delete(ctx, id); err != nil {
			response.Fail(c, err)
			return
		}
		op, err := deletionOf(ctx, deletions, id)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteOperation(c, op)
	}
}

func deletionOf(
	ctx context.Context,
	deletions reading.Deletions,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	all, err := deletions.Snapshot(ctx)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("route/space: delete %s: operations: %w", id, err)
	}
	mine := slices.DeleteFunc(all, func(held domainoperation.Operation) bool {
		return held.Kind != spaceDeleteKind || held.Space != id
	})
	if len(mine) == 0 {
		return domainoperation.Operation{}, problem.New(problem.Internal, "delete of space "+id+" left no operation")
	}
	return slices.MaxFunc(mine, compareCreated), nil
}

func compareCreated(
	a domainoperation.Operation,
	b domainoperation.Operation,
) int {
	return a.CreatedAt.Compare(b.CreatedAt)
}
