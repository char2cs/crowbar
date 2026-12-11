package slot

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

const (
	slotParam     = "slot"
	slotPath      = "/slots/:slot"
	spaceQuery    = "space"
	folderQuery   = "folder"
	modeQuery     = "mode"
	missingFolder = "folder is required"
)

func Register(
	rg *gin.RouterGroup,
	slots Reader,
) {
	rg.GET(slotPath, answers(slots))
}

func answers(slots Reader) gin.HandlerFunc {
	return func(c *gin.Context) {
		folder := c.Query(folderQuery)
		if folder == "" {
			response.WriteErr(c, http.StatusBadRequest, missingFolder)
			return
		}
		views, err := slots.Slots(
			c.Request.Context(),
			c.Query(spaceQuery),
			folder,
			c.Param(slotParam),
			c.Query(modeQuery),
		)
		if err != nil {
			response.Fail(c, err)
			return
		}
		if views == nil {
			views = []model.SlotView{}
		}
		response.WriteQueryOK(c, views)
	}
}
