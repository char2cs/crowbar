package metadata

import (
	_ "embed"

	yaml "gopkg.in/yaml.v3"
)

//go:embed metadata.yaml
var metadataBytes []byte

type Metadata struct {
	Version  Version `yaml:"version"`
	Metadata Info    `yaml:"metadata"`
}

var parsed = parse()

func Get() (
	m *Metadata,
) {
	copied := parsed
	return &copied
}

func parse() (
	m Metadata,
) {
	if err := yaml.Unmarshal(metadataBytes, &m); err != nil {
		return *defaultMetadata()
	}
	return m
}

func GetVersion() string {
	return parsed.Version.Number
}

func defaultMetadata() *Metadata {
	return &Metadata{
		Version: Version{Number: "0.1.0", Codename: "Crowbar"},
		Metadata: Info{
			Name:        "Crowbar",
			Description: "Local, single-user agentic development platform.",
			Author:      "char2cs",
		},
	}
}
