package structure

type Structure struct {
	folders    ReadFolders
	threads    ReadThreads
	extensions ReadExtensions
	owners     ruleOwners
	operations ReadOperations
}

func New(
	folders ReadFolders,
	threads ReadThreads,
	extensions ReadExtensions,
	owners ruleOwners,
	operations ReadOperations,
) *Structure {
	return &Structure{folders: folders, threads: threads, extensions: extensions, owners: owners, operations: operations}
}
