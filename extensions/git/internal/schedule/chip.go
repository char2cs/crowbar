package schedule

const (
	reviewAction = "git.openReview"
	iconOpenPull = "git-pull-request"
)

type Chip struct {
	Icon   *string
	Action *string
}

func (c *Chip) showsOpenPull() bool {
	if c == nil {
		return false
	}
	return pointsTo(c.Action, reviewAction) && pointsTo(c.Icon, iconOpenPull)
}

func pointsTo(
	value *string,
	want string,
) bool {
	return value != nil && *value == want
}
