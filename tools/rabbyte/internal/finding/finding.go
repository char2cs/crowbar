package finding

import "fmt"

type Finding struct {
	Path    string
	Line    int
	Rule    int
	Message string
}

func (finding Finding) String() string {
	return fmt.Sprintf("%s:%d  rule %d  %s", finding.Path, finding.Line, finding.Rule, finding.Message)
}
