package nogitrule

type Allowance interface {
	Allows(file string, identifier string) bool
}
