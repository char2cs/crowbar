package payload

const (
	DiffAdded   = "added"
	DiffDeleted = "deleted"
)

type DiffFilesSpec struct {
	Items string            `yaml:"items"`
	Path  string            `yaml:"path"`
	Diff  string            `yaml:"diff"`
	Kind  string            `yaml:"kind"`
	Whole map[string]string `yaml:"whole"`
}
