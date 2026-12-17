package thread

type Change struct {
	ThreadID  string
	Record    Record
	Version   int64
	Forgotten bool
}
