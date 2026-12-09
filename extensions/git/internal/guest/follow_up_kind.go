package guest

type FollowUpKind string

const (
	FollowOpenIDETab    FollowUpKind = "open-ide-tab"
	FollowOpenThread    FollowUpKind = "open-thread"
	FollowEnterFolder   FollowUpKind = "enter-folder"
	FollowRevealFolder  FollowUpKind = "reveal-folder"
	FollowShowPanel     FollowUpKind = "show-panel"
	FollowOpenNewThread FollowUpKind = "open-new-thread"
	FollowAttach        FollowUpKind = "attach"
)
