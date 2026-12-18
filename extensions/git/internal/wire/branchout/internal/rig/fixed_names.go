package rig

type fixedNames struct{ short string }

func (n fixedNames) Short() string {
	return n.short
}
