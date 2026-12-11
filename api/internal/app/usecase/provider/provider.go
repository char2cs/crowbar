package provider

func New(
	offers Offers,
	choices Choices,
	levels Levels,
	manifest Manifest,
	descriptors Descriptors,
	slash SlashSource,
) Usecase {
	s := &service{
		offers:      offers,
		choices:     choices,
		levels:      levels,
		manifest:    manifest,
		descriptors: descriptors,
		slash:       slash,
	}
	return Usecase{
		Catalog:     s,
		Selection:   s,
		Manifest:    s,
		Descriptors: s,
		Slash:       s,
	}
}
