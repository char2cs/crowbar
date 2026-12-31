package relocation

func New(
	deps Deps,
) Relocator {
	return relocating{
		names:   deps.Names,
		request: deps.Request,
		cancel:  deps.Cancel,
		thread:  deps.Thread,
	}
}
