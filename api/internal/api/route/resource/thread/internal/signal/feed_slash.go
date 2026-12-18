package signal

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	provider "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func slashCatalog(
	reads usecase.Reads,
	slash provider.Slash,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !scope.InSpace(c, reads) {
			return
		}
		catalog, err := slash.SlashCatalog(c.Request.Context(), c.Param(scope.ThreadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, catalog)
	}
}
