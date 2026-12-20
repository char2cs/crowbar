package reading

func New(
	reads Reads,
	icons Icons,
) Reader {
	return &readService{reads: reads, icons: icons}
}
