package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type BlockRenderer struct {
	Lang  string `yaml:"lang"`
	Entry string `yaml:"entry"`
}

func CheckRenderers(
	listing check.Listing,
	renderers []BlockRenderer,
) error {
	key := refuse.Member(refuse.KeyContrib, "block-renderers")
	languages := make([]string, 0, len(renderers))
	for index, renderer := range renderers {
		if err := validateRenderer(listing, refuse.Element(key, index), renderer); err != nil {
			return err
		}
		languages = append(languages, renderer.Lang)
	}
	return refuse.Duplicate(key, languages)
}

func validateRenderer(
	listing check.Listing,
	key string,
	renderer BlockRenderer,
) error {
	if err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "lang"), Value: renderer.Lang}); err != nil {
		return err
	}
	return check.RequireEntry(listing, refuse.Member(key, "entry"), renderer.Entry)
}
