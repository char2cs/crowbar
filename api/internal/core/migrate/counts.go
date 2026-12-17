package migrate

type Counts map[string]int64

func (c Counts) Add(
	o Counts,
) {
	for label, n := range o {
		c[label] += n
	}
}
