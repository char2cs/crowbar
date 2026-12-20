package lease

type liveLockSlot struct {
	token chan struct{}
	refs  int
}
