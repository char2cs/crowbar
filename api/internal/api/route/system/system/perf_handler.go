package system

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

const (
	enabledParam      = "enabled"
	badEnabledMessage = "enabled query parameter must be true or false"
)

type perfHandler struct {
	ring *perf.Ring
}

func (h perfHandler) get(c *gin.Context) {
	response.WriteQueryOK(c, perfData{
		Enabled: h.ring.Enabled(),
		Samples: h.ring.Snapshot(),
	})
}

func (h perfHandler) set(c *gin.Context) {
	on, err := strconv.ParseBool(c.Query(enabledParam))
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, badEnabledMessage)
		return
	}
	h.ring.Reset()
	if on {
		h.ring.Enable()
	}
	if !on {
		h.ring.Disable()
	}
	response.WriteQueryOK(c, perfData{Enabled: on, Samples: []perf.Sample{}})
}
