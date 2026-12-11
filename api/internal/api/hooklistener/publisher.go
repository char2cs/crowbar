package hooklistener

type Publisher interface {
	Publish(url string) error
}
