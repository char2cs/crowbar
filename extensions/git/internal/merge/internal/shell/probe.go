package shell

type Probe interface {
	Exists(path string) bool
	GitDir(dir string) string
	Abort(dir string) error
}
