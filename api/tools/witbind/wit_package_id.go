package witbind

type WitPackageID struct {
	Namespace string
	Name      string
	Version   string
}

func (id WitPackageID) String() string {
	base := id.Namespace + witNamespaceSeparator + id.Name
	if id.Version == "" {
		return base
	}
	return base + witVersionSeparator + id.Version
}

func (id WitPackageID) Qualify(name string) string {
	base := id.Namespace + witNamespaceSeparator + id.Name + witPathSeparator + name
	if id.Version == "" {
		return base
	}
	return base + witVersionSeparator + id.Version
}
