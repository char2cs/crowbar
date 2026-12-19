package read

func New(
	registry Registry,
	snapshots Snapshots,
) Reads {
	return &readService{registry: registry, snapshots: snapshots}
}
