package manifest

import (
	"bytes"
	"errors"
	"io"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const reasonOneDoc = "the manifest must be one YAML document"

func decode(data []byte) (
	parsed document.Manifest,
	err error,
) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(&parsed); err != nil {
		return document.Manifest{}, refuse.Classify(err)
	}
	if err = decoder.Decode(&yaml.Node{}); !errors.Is(err, io.EOF) {
		return document.Manifest{}, refuse.Reject(refuse.KeyDocument, reasonOneDoc)
	}
	return parsed, nil
}
