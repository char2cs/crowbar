package containment

import (
	"bytes"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const (
	wacogoFrame = "partite-ai/wacogo"
	wazeroFrame = "tetratelabs/wazero"
)

func Blame(
	marker InflightMarker,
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
