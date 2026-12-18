package provider

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	providerselection "github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func replace(
	selection providerselection.Selection,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		var in replaceBody
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		resolved, err := selection.ReplaceChoices(c.Request.Context(), preferencesOf(in.Providers))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, viewsOf(resolved))
	}
}

func preferencesOf(
	in []preferenceBody,
) (
	prefs []domain.AgentProviderPreference,
) {
	prefs = make([]domain.AgentProviderPreference, len(in))
	for i, p := range in {
		prefs[i] = domain.AgentProviderPreference{
			ProviderID:  p.ID,
			Priority:    i,
			Disabled:    p.Disabled,
			MCPDisabled: p.MCPDisabled,
		}
	}
	return prefs
}
