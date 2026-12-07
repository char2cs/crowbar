package spec

const (
	SurfaceChat     = "chat"
	SurfaceTerminal = "terminal"
)

type SurfaceSpec struct {
	Channel   Channel `yaml:"channel"`
	StartHere bool    `yaml:"start_here"`
}

func KnownSurfaceKind(name string) bool {
	return name == SurfaceChat || name == SurfaceTerminal
}
