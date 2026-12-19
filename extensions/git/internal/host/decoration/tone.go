package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func toneOf(name string) types.Tone {
	for tone := types.ToneNeutral; tone <= types.ToneAccent; tone++ {
		if tone.String() == name {
			return tone
		}
	}
	return types.ToneNeutral
}
