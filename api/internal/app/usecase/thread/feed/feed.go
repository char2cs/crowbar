package feed

func New(
	pages Pages,
) Feeds {
	return &feedService{pages: pages}
}
