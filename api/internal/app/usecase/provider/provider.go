package provider

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/catalog"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/manifest"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
)

func New(
	offers catalog.Offers,
	choices selection.Choices,
	levels selection.Levels,
	manifestPort manifest.Manifest,
	descriptors descriptor.Descriptor,
	slashSource slash.Source,
	places slash.Places,
) Usecase {
	return Usecase{
		Catalog:     catalog.New(offers, choices),
		Selection:   selection.New(choices, levels),
		Manifest:    manifest.New(manifestPort),
		Descriptors: descriptor.New(descriptors),
		Slash:       slash.New(slashSource, places),
	}
}
