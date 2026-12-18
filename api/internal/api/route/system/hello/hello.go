package hello

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/response/upgrade"
)

type Hello struct {
	engineVersion string
}

func New(
	version string,
) *Hello {
	return &Hello{engineVersion: version}
}

func (h *Hello) Register(
	router gin.IRouter,
) {
	router.Any(legacyPattern, RejectLegacy)
	router.GET(helloPath, h.serve)
}

func (h *Hello) serve(
	c *gin.Context,
) {
	revision, err := strconv.Atoi(c.Query(revisionParam))
	if err != nil || revision < 0 {
		response.WriteErr(c, http.StatusBadRequest, badRevisionText)
		return
	}
	if revision < MinClientRevision {
		upgrade.Required(c)
		return
	}
	response.WriteQueryOK(
		c,
		Answer{
			EngineVersion:     h.engineVersion,
			APIRevision:       APIRevision,
			Features:          shared(c.Query(featuresParam)),
			WitWorlds:         []string{WitWorld},
			MinClientRevision: MinClientRevision,
		},
	)
}

func shared(
	sent string,
) []string {
	offered := strings.Split(sent, featureSeparator)
	for i, feature := range offered {
		offered[i] = strings.TrimSpace(feature)
	}
	supported := []string{FeaturePaneModal, FeatureConstraint}
	return slices.DeleteFunc(supported, func(feature string) bool {
		return !slices.Contains(offered, feature)
	})
}
