package relocation

func New(
	deps Deps,
) Relocator {
	return relocating{
		request: deps.Request,
		cancel:  deps.Cancel,
		thread:  deps.Thread,
	}
}
