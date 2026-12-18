package safemode

import (
	"bytes"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

const (
	wacogoFrame = "partite-ai/wacogo"
	wazeroFrame = "tetratelabs/wazero"
)

func Blame(
	marker inflight.Marker,
	crash []byte,
) []domain.ExtensionID {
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
