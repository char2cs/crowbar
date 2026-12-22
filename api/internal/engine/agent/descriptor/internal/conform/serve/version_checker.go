package serve

type VersionChecker interface {
	CheckVersion(actual string) error
}
