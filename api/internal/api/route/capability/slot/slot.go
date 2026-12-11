package slot

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
)

const (
	slotParam    = "slot"
	slotPath     = "/slots/:slot"
	footerSlot   = "new-thread.footer"
	spaceQuery   = "space"
	folderQuery  = "folder"
	modeQuery    = "mode"
	missingSpace = "space is required"
	missingFold  = "folder is required"
	unknownSlot  = "unknown slot"
)

func Register(
	rg *gin.RouterGroup,
	puller Puller,
) {
	rg.GET(slotPath, answers(puller))
}

func answers(puller Puller) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Param(slotParam) != footerSlot {
			response.WriteErr(c, http.StatusNotFound, unknownSlot)
			return
		}
		query, message := parseQuery(c)
		if message != "" {
			response.WriteErr(c, http.StatusBadRequest, message)
			return
		}
		contributions, err := puller.Pull(c.Request.Context(), query)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, nonNil(contributions))
	}
}

func parseQuery(c *gin.Context) (
	query slot.Query,
	message string,
) {
	query = slot.Query{
		Space:  c.Query(spaceQuery),
		Folder: c.Query(folderQuery),
		Mode:   c.Query(modeQuery),
	}
	if query.Space == "" {
		return query, missingSpace
	}
	if query.Folder == "" {
		return query, missingFold
	}
	return query, ""
}

func nonNil(contributions []slot.Contribution) []slot.Contribution {
	if contributions == nil {
		return []slot.Contribution{}
	}
	return contributions
}
