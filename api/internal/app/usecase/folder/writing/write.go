package writing

func New(
	creates Creates,
	renames Renames,
) Writer {
	return &writeService{creates: creates, renames: renames}
}
