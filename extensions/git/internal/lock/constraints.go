package lock

type Constraints interface {
	Set(
		folder string,
		rules []Rule,
	) error
}
