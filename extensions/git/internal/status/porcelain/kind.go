package porcelain

type Kind string

const (
	KindModified  Kind = "M"
	KindAdded     Kind = "A"
	KindDeleted   Kind = "D"
	KindRenamed   Kind = "R"
	KindUntracked Kind = "U"
	KindIgnored   Kind = "!"
)
