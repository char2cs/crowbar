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
	earlier := found.Manifest > 0 && found.Manifest < SupportedManifest
	if earlier {
		return refuse.Reject(refuse.KeyManifest, reasonEarlier)
	}
	return checkWorld(found.World)
}

func checkWorld(world string) error {
	declared, ok := Declared(world)
	if !ok {
		return nil
	}
	against := Compare(declared, Supported())
	if against < 0 {
		return refuse.Reject(refuse.KeyWorld, reasonEarlier)
	}
	if against > 0 {
		return NeedsNewer{Key: refuse.KeyWorld, Reason: fmt.Sprintf("%s is newer than %s@%d.%d.0", world, Name, supportedMajor, supportedMinor)}
	}
	return nil
}
