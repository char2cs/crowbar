package migration

type userFolderPlan struct {
	rooted  []spaceFolder
	beneath []spaceFolder
	skipped []spaceItem
}
