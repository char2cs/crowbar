package exposure

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const msgDeviceConnectionsLocal = "device connections can only be changed from this computer"

type handlers struct {
	access Access
}

func (h handlers) get(c *gin.Context) {
	response.WriteQueryOK(c, respond(h.access.Status()))
}

func (h handlers) put(c *gin.Context) {
	if c.Request.TLS != nil {
		response.WriteErr(c, http.StatusForbidden, msgDeviceConnectionsLocal)
		return
	}
	var req struct {
		Enabled bool   `json:"enabled"`
		Address string `json:"address"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return
	}
	if !req.Enabled {
		h.disable(c)
		return
	}
	h.enable(c, req.Address)
}

func (h handlers) disable(c *gin.Context) {
	st, err := h.access.Disable()
	if err != nil {
		response.WriteErr(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.WriteQueryOK(c, respond(st))
}

func (h handlers) enable(
	c *gin.Context,
	address string,
) {
	st, err := h.access.Enable(address)
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return
	}
	response.WriteQueryOK(c, respond(st))
}
