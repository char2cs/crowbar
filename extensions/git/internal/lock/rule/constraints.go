package rule

type Constraints interface {
	Set(
		folder string,
		rules []Rule,
	) error
}
