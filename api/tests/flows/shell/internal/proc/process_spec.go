package proc

type ProcessSpec struct {
	Path string
	Env  []string
	Dir  string
	Log  string
}
