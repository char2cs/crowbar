package content

import (
	"encoding/base64"
	"fmt"
	"slices"
	"unicode/utf8"
)

const (
	encodingUTF8   = "utf8"
	encodingBase64 = "base64"
)

func decodeContent(
	content string,
	encoding string,
) (
	[]byte,
	error,
) {
	switch encoding {
	case "", encodingUTF8:
		return []byte(content), nil
	case encodingBase64:
		data, err := base64.StdEncoding.DecodeString(content)
		if err != nil {
			return nil, fmt.Errorf("decode base64: %w", err)
		}
		return data, nil
	default:
		return nil, fmt.Errorf("unsupported encoding %q", encoding)
	}
}

func encodeBase64(
	data []byte,
) string {
	return base64.StdEncoding.EncodeToString(data)
}

func isBinary(
	data []byte,
) bool {
	hasNul := slices.Contains(data, 0)
	return hasNul || !utf8.Valid(data)
}
