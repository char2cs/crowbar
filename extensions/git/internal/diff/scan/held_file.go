package scan

type heldFile struct {
	path      int
	oldPath   int
	oldMode   int
	newMode   int
	hunks     int
	isPartial bool
	isBinary  bool
}
