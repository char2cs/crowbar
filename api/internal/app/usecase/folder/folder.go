package folder

func New(
	reads Reads,
	creates Creates,
	renames Renames,
	moves Moves,
	deletes Deletes,
	iconFolders IconFolders,
	iconExtensions IconExtensions,
) Usecase {
	s := &service{
		reads:          reads,
		creates:        creates,
		renames:        renames,
		moves:          moves,
		deletes:        deletes,
		iconFolders:    iconFolders,
		iconExtensions: iconExtensions,
	}
	return Usecase{Reader: s, Writer: s, Arranger: s}
}
