package snapshot

type Announcer interface {
	Announce(
		announcement Announcement,
	)
}
