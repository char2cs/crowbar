package structure

type Space struct {
	operations SpaceOperations
	intents    SpaceIntents
	folders    SpaceFolders
	threads    SpaceThreads
	extensions SpaceExtensions
	records    SpaceRecords
}

func NewSpace(
	operations SpaceOperations,
	intents SpaceIntents,
	folders SpaceFolders,
	threads SpaceThreads,
	extensions SpaceExtensions,
	records SpaceRecords,
) *Space {
	return &Space{
		operations: operations,
		intents:    intents,
		folders:    folders,
		threads:    threads,
		extensions: extensions,
		records:    records,
	}
}
