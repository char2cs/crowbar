package folder

type Refresher interface {
	Refresh(
		space string,
		folder Folder,
	) error
}
