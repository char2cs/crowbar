package persistence

type TempFile = tempFile

func (b *Buffer) SetTempCreator(
	create func(string, string) (TempFile, error),
) {
	b.createTemp = create
}
