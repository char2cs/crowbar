package safemode

import (
	"bytes"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

const (
	wacogoFrame = "partite-ai/wacogo"
	wazeroFrame = "tetratelabs/wazero"
)

func Blame(
	marker inflight.Marker,
	crash []byte,
) []extension.ID {
	if marker.Clean {
		return nil
	}
	inWacogo := bytes.Contains(crash, []byte(wacogoFrame))
	inWazero := bytes.Contains(crash, []byte(wazeroFrame))
	if !inWacogo && !inWazero {
		return nil
	}
	return marker.IDs
}

const safeModeExits = 3

func Decide(
	exits []Exit,
) []extension.ID {
	if len(exits) < safeModeExits {
		return nil
	}
	latest := exits[len(exits)-safeModeExits:]
	common := slices.Clone(latest[0].Blamed)
	for _, exit := range latest[1:] {
		common = slices.DeleteFunc(common, func(id extension.ID) bool {
			return !slices.Contains(exit.Blamed, id)
		})
	}
	slices.Sort(common)
	return slices.Compact(common)
}
