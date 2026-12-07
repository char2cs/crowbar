package manifest_test

import (
	"testing"
)

func TestValidateFolders(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "icon source without label", old: "label: GitHub, ", replacement: `label: "", `, key: "contributes.folders.icon-sources[0].label"},
		{name: "icon source repeated", old: "icon-sources: [{ id: forge, label: GitHub, icon: star }]", replacement: "icon-sources: [{ id: forge, label: GitHub, icon: star }, { id: forge, label: Other, icon: star }]", key: "contributes.folders.icon-sources"},
	})
}
