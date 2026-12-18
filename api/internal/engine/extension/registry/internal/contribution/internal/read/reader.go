package read

import (
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/convert"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Reader struct {
	packages Package
}

func NewReader(
	packages Package,
) *Reader {
	return &Reader{packages: packages}
}

func (r *Reader) Read(
	unpacked bundle.Unpacked,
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
	declared = ask.From(parsed, sources)
	offer = Offer{
		ID:        unpacked.ID,
		Entry:     set.Entry{ID: parsed.ID, Name: parsed.Name, Author: parsed.Author, Description: parsed.Description, Contributions: set.From(parsed)},
		Provides:  provides,
		Uses:      convert.Each(parsed.Uses, used),
		Tools:     sources,
		Templates: maps.Clone(declared.Templates),
		Emits:     emits,
	}
	return offer, declared, parsed.StorageVersion, nil
}
