package slot

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

const (
	slotParam   = "slot"
	slotPath    = "/slots/:slot"
	spaceQuery  = "space"
	folderQuery = "folder"
	modeQuery   = "mode"
)

func Register(
	rg *gin.RouterGroup,
	slots Reader,
) {
	rg.GET(slotPath, answers(slots))
}

func answers(slots Reader) gin.HandlerFunc {
	return func(c *gin.Context) {
		views, err := slots.Slots(
			c.Request.Context(),
			c.Query(spaceQuery),
			c.Query(folderQuery),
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
