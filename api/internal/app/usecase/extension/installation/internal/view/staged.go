package view

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func Staged(
	review notice.Review[registry.Entry],
) *extensionview.StagedView {
	held := Adds(review.Current.Contributions)
	added := slices.DeleteFunc(Adds(review.Entry.Contributions), func(item extensionview.Add) bool {
		return slices.Contains(held, item)
	})
	changed := slices.DeleteFunc(Tools(review.Entry.Contributions.Tools), func(item extensionview.Tool) bool {
		return !slices.Contains(review.Tools, item.Name)
	})
	return &extensionview.StagedView{
		Version:   review.Version,
		Adds:      added,
		Tools:     changed,
		Grants:    review.Grants,
		Templates: review.Commands,
		Review:    review.Digest,
	}
}
