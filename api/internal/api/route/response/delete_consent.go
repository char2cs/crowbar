package response

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

const (
	DiscardWorkHeader = "Crowbar-Discard-Work"
	discardWorkValue  = "true"
)

func DeleteConsentOf(
	c *gin.Context,
) operation.DeleteConsent {
	if c.GetHeader(DiscardWorkHeader) == discardWorkValue {
		return operation.DiscardWorkAtRisk
	}
	return operation.KeepWorkAtRisk
}
