package nogitrule

type Allowance interface {
	Allows(file, identifier string) bool
}
