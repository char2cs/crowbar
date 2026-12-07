package operation

type Kind string

const ThreadCreate Kind = "thread.create"

func (k Kind) String() string { return string(k) }
