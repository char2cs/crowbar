package rest

import (
	"fmt"
	"strings"
)

const (
	MostPages = 10

	perPage   = 100
	pageQuery = "%s%sper_page=%d&page=%d"
)

func Pages[T any](
	c Client,
	path string,
	most int,
) (
	items []T,
	complete bool,
	err error,
) {
	separator := "?"
	if strings.Contains(path, separator) {
		separator = "&"
	}
	items = []T{}
	for number := 1; number <= most+1; number++ {
		page := []T{}
		if err = c.Get(fmt.Sprintf(pageQuery, path, separator, perPage, number), &page); err != nil {
			return nil, false, err
		}
		items = append(items, page...)
		if len(page) < perPage {
			return items, len(items) <= most*perPage, nil
		}
	}
	return items, false, nil
}
