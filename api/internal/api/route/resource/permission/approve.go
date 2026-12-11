package permission

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const grantIDSeparator = ":"

var (
	errApproveBody  = problem.New(problem.InvalidArgument, "approve body must be {extension, grant}")
	errUnknownGrant = problem.New(problem.InvalidArgument, "unknown grant")
)

func approve(
	approvals usecase.Approvals,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in approveBody
		bindFailed := c.ShouldBindJSON(&in) != nil
		namesIncomplete := in.Extension == "" || in.Grant == ""
		if bindFailed || namesIncomplete {
			response.Fail(c, errApproveBody)
			return
		}
		id := in.Extension + grantIDSeparator + in.Grant
		if err := approvals.Approve(c.Request.Context(), id, clientID(c)); err != nil {
			response.Fail(c, invalidWhenUnknown(err))
			return
		}
		response.WriteMutationOK(c, http.StatusOK, id)
	}
}

func invalidWhenUnknown(
	err error,
) error {
	if problem.CodeOf(err) == problem.NotFound {
		return errUnknownGrant
	}
	return err
}
