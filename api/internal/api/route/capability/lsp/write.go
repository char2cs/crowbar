package lsp

import (
	"encoding/json"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/libs"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

const nullJSON = "null"

func writeRaw(
	c *gin.Context,
	raw json.RawMessage,
	err error,
) {
	if err != nil {
		libs.Fail(c, err)
		return
	}
	if len(raw) == 0 {
		libs.WriteQueryOK(c, json.RawMessage(nullJSON))
		return
	}
	libs.WriteQueryOK(c, raw)
}

func writeLocations(
	c *gin.Context,
	locations []domlsp.Location,
	err error,
) {
	if err != nil {
		libs.Fail(c, err)
		return
	}
	if locations == nil {
		libs.WriteQueryOK(c, []domlsp.Location{})
		return
	}
	libs.WriteQueryOK(c, locations)
}

func writeValue[T any](
	c *gin.Context,
	value T,
	err error,
) {
	if err != nil {
		libs.Fail(c, err)
		return
	}
	libs.WriteQueryOK(c, value)
}
