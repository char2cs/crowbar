package attachment

func New(
	storage Storage,
) Attachments {
	return &attachmentService{storage: storage}
}
