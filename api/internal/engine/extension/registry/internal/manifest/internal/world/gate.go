package world

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func Gate(data []byte) error {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return refuse.Classify(err)
	}
	if err := checkKeys(&document); err != nil {
		return err
	}
	var found versionProbe
	if err := document.Decode(&found); err != nil {
		return refuse.Classify(err)
	}
	if found.Manifest > SupportedManifest {
		return NeedsNewer{Key: refuse.KeyManifest, Reason: fmt.Sprintf("schema version %d, this Crowbar reads %d", found.Manifest, SupportedManifest)}
	}
	return checkWorldNewer(found.World)
}

func checkWorldNewer(world string) error {
	declared, ok := Declared(world)
	if !ok || Compare(declared, Supported()) <= 0 {
		return nil
	}
	return NeedsNewer{Key: refuse.KeyWorld, Reason: fmt.Sprintf("%s is newer than %s@%d.0.0", world, Name, supportedMajor)}
}
