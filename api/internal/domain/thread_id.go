package domain

type ThreadID string

func (t ThreadID) String() string { return string(t) }
