package forge

type FetchResponse struct {
	Status      int
	ContentType string
	Body        []byte
}
