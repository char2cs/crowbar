package conform

type VersionChecker interface {
	CheckVersion(actual string) error
}
