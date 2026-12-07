package attachment

type StoredAttachment struct {
	Ref         string
	FileName    string
	Size        int
	ContentType string
}
