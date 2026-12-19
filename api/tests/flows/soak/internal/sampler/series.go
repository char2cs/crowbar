package sampler

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

type Series []Sample

func seriesHeader() []string {
	return []string{"at_ms", "pid", "rss_kib", "goroutines", "expired_leases", "dead_letters"}
}

func (s Series) After(
	warmup time.Duration,
) (
	measured Series,
) {
	for _, sample := range s {
		if sample.At >= warmup {
			measured = append(measured, sample)
		}
	}
	return measured
}

func (s Series) WriteCSV(
	w io.Writer,
) error {
	out := csv.NewWriter(w)
	if err := out.Write(seriesHeader()); err != nil {
		return fmt.Errorf("write series: %w", err)
	}
	for _, sample := range s {
		if err := out.Write(sample.fields()); err != nil {
			return fmt.Errorf("write series: %w", err)
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return fmt.Errorf("write series: %w", err)
	}
	return nil
}

func (s Sample) fields() []string {
	return []string{
		strconv.FormatInt(s.At.Milliseconds(), 10),
		strconv.Itoa(s.PID),
		strconv.FormatInt(s.RSSKiB, 10),
		strconv.Itoa(s.Goroutines),
		strconv.Itoa(s.ExpiredLeases),
		strconv.Itoa(s.DeadLetters),
	}
}
