package structure

type Structure struct {
	folders    ReadFolders
	threads    ReadThreads
	extensions ReadExtensions
	operations ReadOperations
}

func New(
	folders ReadFolders,
	threads ReadThreads,
	extensions ReadExtensions,
	operations ReadOperations,
) *Structure {
	return &Structure{folders: folders, threads: threads, extensions: extensions, operations: operations}
}
