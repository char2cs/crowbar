package listing

type Checkout struct {
	Key              string
	Root             string
	Kind             Kind
	BadgeKey         string
	IgnoredEntries   []string
	UntrackedEntries []string
}
