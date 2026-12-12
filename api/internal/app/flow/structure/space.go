package structure

type Space struct {
	starter    SpaceStarter
	settler    SpaceSettler
	intents    SpaceIntents
	folders    SpaceFolders
	threads    SpaceThreads
	extensions SpaceExtensions
	records    SpaceRecords
}

func NewSpace(
	starter SpaceStarter,
	settler SpaceSettler,
	intents SpaceIntents,
	folders SpaceFolders,
	threads SpaceThreads,
	extensions SpaceExtensions,
	records SpaceRecords,
) *Space {
	return &Space{
		starter:    starter,
		settler:    settler,
		intents:    intents,
		folders:    folders,
		threads:    threads,
		extensions: extensions,
		records:    records,
	}
}
