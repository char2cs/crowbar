package extension

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
)

func contributions(
	reader usecase.Reader,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		snapshot := reader.Contributions()
		view := contributionsView{
			Cursor:     snapshot.Revision,
			Extensions: make([]entryView, 0, len(snapshot.Entries)),
		}
		for _, entry := range snapshot.Entries {
			view.Extensions = append(view.Extensions, entryView{
				ID:       entry.ID,
				Name:     entry.Name,
				UIDigest: entry.UIDigest,
				IDETabs:  entry.Contributions.IDETabs,
				Views:    entry.Contributions.Views,
				Modals:   entry.Contributions.Modals,
				Commands: entry.Contributions.Commands,
				Actions:  entry.Contributions.Actions,
				Slots:    entry.Contributions.Slots,
			})
		}
		response.WriteQueryOK(c, view)
	}
}
