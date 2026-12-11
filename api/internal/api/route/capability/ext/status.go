package ext

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Status struct {
	Instances    int    `json:"instances"`
	MemoryBytes  uint64 `json:"memoryBytes"`
	Calls        uint64 `json:"calls"`
	Timeouts     uint64 `json:"timeouts"`
	Crashes      uint64 `json:"crashes"`
	CacheEntries int    `json:"cacheEntries"`
	LastLimit    string `json:"lastLimit"`
	P50Millis    int64  `json:"p50Ms"`
	P95Millis    int64  `json:"p95Ms"`
}

func status(
	statuses Statuses,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		id, err := domain.NewExtensionID(c.Param(idParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		current, err := statuses.Status(id)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, current)
	}
}
