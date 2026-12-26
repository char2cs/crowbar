package attachment

type UploadRequest struct {
	Thread string
	ID     string
	Name   string
	Data   []byte
}
