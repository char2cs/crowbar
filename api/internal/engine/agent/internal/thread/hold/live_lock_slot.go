package hold

type liveLockSlot struct {
	token chan struct{}
	refs  int
}
