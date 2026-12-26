package limit

import (
	"fmt"
	"time"
)

type Row struct {
	Name       string
	Limit      int64
	Percentile int
	Memory     bool
	Package    string
	Test       string
	Benchmark  bool
}

func (r Row) Format(
	value int64,
) string {
	if r.Memory {
		return fmt.Sprintf("%.2f MiB", float64(value)/mebibyte)
	}
	return time.Duration(value).Round(time.Microsecond).String()
}

func (r Row) Statistic() string {
	if r.Percentile == Maximum {
		return "max"
	}
	return fmt.Sprintf("p%d", r.Percentile)
}
