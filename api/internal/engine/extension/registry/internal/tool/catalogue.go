package tool

type Catalogue interface {
	Set(
		extensionID string,
		definitions []Definition,
	)
	Drop(extensionID string)
	Tools(extensionID string) []Definition
	Hermes(installOrder []string) (selection Selection)
}
