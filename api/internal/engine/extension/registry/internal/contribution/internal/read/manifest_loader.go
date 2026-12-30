package read

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	pagePrefix   = layout.UIDir + "/"
	digestFormat = "sha256:%x"
)

type manifestLoader struct {
	packages Package
}

func NewLoader(
	packages Package,
) Loader {
	return &manifestLoader{packages: packages}
}

func (r *manifestLoader) Read(
	unpacked unpack.Result,
) (
	offer Offer,
	declared grant.Ask,
	storage int,
	err error,
) {
	data, err := r.packages.Manifest(unpacked.ID)
	if err != nil {
		return Offer{}, grant.Ask{}, 0, err
	}
	parsed, err := manifest.Parse(data)
	if err != nil {
		return Offer{}, grant.Ask{}, 0, err
	}
	sources, err := r.toolSources(unpacked.ID, parsed.Contributes.Tools)
	if err != nil {
		return Offer{}, grant.Ask{}, 0, err
	}
	emits, err := r.emits(unpacked.ID, parsed.Events.Emit)
	if err != nil {
		return Offer{}, grant.Ask{}, 0, err
	}
	provides, err := r.provides(unpacked.ID, parsed.Provides)
	if err != nil {
		return Offer{}, grant.Ask{}, 0, err
	}
	declared = set.Ask(parsed, sources)
	contributions := set.From(parsed)
	if err = r.assets(unpacked.ID, &contributions); err != nil {
		return Offer{}, grant.Ask{}, 0, err
	}
	offer = Offer{
		ID: unpacked.ID,
		Entry: set.Entry{
			ID:            parsed.ID,
			Name:          parsed.Name,
			Author:        parsed.Author,
			Description:   parsed.Description,
			UIDigest:      pageDigest(parsed.Files),
			Contributions: contributions,
		},
		Provides:  provides,
		Uses:      check.Each(parsed.Uses, used),
		Tools:     sources,
		Templates: maps.Clone(declared.Templates),
		Emits:     emits,
	}
	return offer, declared, parsed.StorageVersion, nil
}

func pageDigest(
	files map[string]string,
) string {
	var listing strings.Builder
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if strings.HasPrefix(name, pagePrefix) {
			listing.WriteString(name + "\x00" + files[name] + "\n")
		}
	}
	if listing.Len() == 0 {
		return ""
	}
	return fmt.Sprintf(digestFormat, sha256.Sum256([]byte(listing.String())))
}
