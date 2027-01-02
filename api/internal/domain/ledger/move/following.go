package move

import "slices"

func (m Move) LettingIn(
	row string,
	following []string,
) Move {
	m.Following = slices.DeleteFunc(slices.Clone(m.Following), func(there string) bool {
		return there == row
	})
	if len(following) == 0 {
		m.Following = append(m.Following, row)
		return m
	}
	if at := slices.Index(m.Following, following[0]); at >= 0 {
		m.Following = slices.Insert(m.Following, at, row)
	}
	return m
}
