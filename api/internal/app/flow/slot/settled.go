package slot

type settled struct {
	index        int
	contribution Contribution
	dropped      bool
}
