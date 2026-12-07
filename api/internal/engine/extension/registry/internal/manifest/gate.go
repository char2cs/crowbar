package manifest

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func checkGate(data []byte) error {
	var found versionProbe
	if err := yaml.Unmarshal(data, &found); err != nil {
		return classify(err)
	}
	if found.Manifest > SupportedManifest {
		return NeedsNewer{Key: keyManifest, Reason: fmt.Sprintf("schema version %d, this Crowbar reads %d", found.Manifest, SupportedManifest)}
	}
	return checkWorldNewer(found.World)
}

func checkWorldNewer(world string) error {
	declared, ok := worldVersion(world)
	if !ok || compareVersions(declared, supportedWorld()) <= 0 {
		return nil
	}
	return NeedsNewer{Key: keyWorld, Reason: fmt.Sprintf("%s is newer than %s@%d.0.0", world, WorldName, supportedMajor)}
}
