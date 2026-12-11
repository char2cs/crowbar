package thread

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model"
	provider "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func slashCatalog(
	reads usecase.Reads,
	slash provider.Slash,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !inSpace(c, reads) {
			return
		}
		catalog, err := slash.SlashCatalog(c.Request.Context(), c.Param(threadParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		items := make([]model.ProviderSlashItemView, 0, len(catalog.Items))
		for _, item := range catalog.Items {
			items = append(items, model.ProviderSlashItemView{
				ID:          item.ID,
				Kind:        item.Kind,
				Label:       item.Label,
				Description: item.Description,
				InsertText:  item.InsertText,
				Source:      item.Source,
				Terminal:    item.Terminal,
			})
		}
		response.WriteQueryOK(c, model.ProviderSlashCatalogView{
			ProviderID:   catalog.ProviderID,
			Completeness: catalog.Completeness,
			Items:        items,
			Warnings:     append([]string{}, catalog.Warnings...),
		})
	}
}
