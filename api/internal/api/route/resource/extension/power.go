package extension

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	extensionpower "github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
)

func enable(
	power extensionpower.Power,
) (
	handler gin.HandlerFunc,
) {
	return switched(
		func(
			ctx context.Context,
			id string,
		) error {
			return power.Enable(ctx, id, paired.ClientID(ctx))
		},
		http.StatusOK,
	)
}

func disable(
	power extensionpower.Power,
) (
	handler gin.HandlerFunc,
) {
	return switched(power.Disable, http.StatusOK)
}

func restart(
	power extensionpower.Power,
) (
	handler gin.HandlerFunc,
) {
	return switched(
		func(
			_ context.Context,
			id string,
		) error {
			return power.Restart(id)
		},
		http.StatusAccepted,
	)
}

func switched(
	verb func(
		ctx context.Context,
		id string,
	) error,
	status int,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id := c.Param(idParam)
		if err := verb(c.Request.Context(), id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteMutationOK(c, status, id)
	}
}
