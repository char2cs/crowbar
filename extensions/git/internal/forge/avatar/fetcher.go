package avatar

type Fetcher interface {
	Fetch(req FetchRequest) (resp FetchResponse, err error)
}
