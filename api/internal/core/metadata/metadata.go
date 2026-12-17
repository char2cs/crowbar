package metadata

import (
	_ "embed"
	"fmt"

	yaml "gopkg.in/yaml.v3"
)

//go:embed metadata.yaml
var metadataBytes []byte

type Metadata struct {
	Version  Version `yaml:"version"`
	Metadata Info    `yaml:"metadata"`
}

func Load() (
	m *Metadata,
	err error,
) {
	m = &Metadata{}
	if err = yaml.Unmarshal(metadataBytes, m); err != nil {
		return nil, fmt.Errorf("metadata: parse embedded metadata.yaml: %w", err)
	}
	return m, nil
}
