package thread

type liveLockSlot struct {
	token chan struct{}
	refs  int
}
