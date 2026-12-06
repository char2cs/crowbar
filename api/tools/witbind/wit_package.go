package witbind

type WitPackage struct {
	ID         WitPackageID
	Interfaces []*WitInterface
	Worlds     []*WitWorld
}
