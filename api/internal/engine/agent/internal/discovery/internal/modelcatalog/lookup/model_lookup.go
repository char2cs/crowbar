package lookup

type ModelLookup interface {
	Models(id string) []string
	DefaultModel(id string) string
}
