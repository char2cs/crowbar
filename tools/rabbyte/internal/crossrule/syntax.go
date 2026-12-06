package crossrule

type syntax struct {
	accept        func(path string) bool
	keys          []string
	anyValue      bool
	prefixes      []string
	relativeOnly  bool
	siblingOnly   bool
	crateRelative bool
}
