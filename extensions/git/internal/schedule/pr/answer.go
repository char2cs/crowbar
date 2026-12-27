package pr

type Answer struct {
	Pull      *PullRequest
	Protected bool
	Answered  bool
}

func (a Answer) Status() Pull {
	if a.Pull == nil {
		return PullNone
	}
	switch status := Pull(a.Pull.Status); status {
	case PullNone, PullOpen, PullMerged, PullClosed:
		return status
	default:
		return PullNone
	}
}
