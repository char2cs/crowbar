package thread

const (
	SurfaceChat     = "chat"
	SurfaceTerminal = "terminal"
)

func KnownSurface(
	surface string,
) bool {
	return surface == "" || surface == SurfaceChat || surface == SurfaceTerminal
}
