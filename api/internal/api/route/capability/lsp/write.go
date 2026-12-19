package lsp

import (
	"encoding/json"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

const nullJSON = "null"

func writeRaw(
	c *gin.Context,
	raw json.RawMessage,
	err error,
) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	if len(raw) == 0 {
		response.WriteQueryOK(c, json.RawMessage(nullJSON))
		return
	}
	response.WriteQueryOK(c, raw)
}

func writeLocations(
	c *gin.Context,
	locations []span.Location,
	err error,
) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	if locations == nil {
		response.WriteQueryOK(c, []span.Location{})
		return
	}
	response.WriteQueryOK(c, locations)
}

func writeValue[T any](
	c *gin.Context,
	value T,
	err error,
) {
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.WriteQueryOK(c, value)
}
