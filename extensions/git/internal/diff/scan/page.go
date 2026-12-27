package scan

type Page struct {
	Files []ChangedFile `json:"files"`
	Next  *Position     `json:"next"`
}

func (p Page) With(rest Page) Page {
	return Page{Files: append(p.Files, rest.Files...), Next: rest.Next}
}
