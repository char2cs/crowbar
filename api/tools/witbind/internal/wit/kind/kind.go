package kind

type Kind int

const (
	Primitive Kind = iota
	Named
	Alias
	Record
	Variant
	Enum
	Flags
	Resource
	List
	Option
	Result
	Tuple
	Own
	Borrow
)
