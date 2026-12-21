package ident

const (
	PathSeparator         = "/"
	witNamespaceSeparator = ":"
	VersionSeparator      = "@"
)

type PackageID struct {
	Namespace string
	Name      string
	Version   string
}

func (id PackageID) String() string {
	base := id.Namespace + witNamespaceSeparator + id.Name
	if id.Version == "" {
		return base
	}
	return base + VersionSeparator + id.Version
}

func (id PackageID) Qualify(name string) string {
	base := id.Namespace + witNamespaceSeparator + id.Name + PathSeparator + name
	if id.Version == "" {
		return base
	}
	return base + VersionSeparator + id.Version
}
