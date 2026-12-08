package conform

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"
)

const separator = "\x00"

var ErrBlocked = errors.New("conform: descriptor has errors")

type Gate struct {
	catalog Catalog

	mu      sync.Mutex
	reports map[string]gateEntry
}

func NewGate(catalog Catalog) *Gate {
	return &Gate{catalog: catalog, reports: map[string]gateEntry{}}
}

func (g *Gate) Require(
	homeDir string,
	id string,
) error {
	source, found := g.catalog.SourceFor(homeDir, id)
	if !found {
		return nil
	}
	report := g.report(source)
	if fallsBack(g.catalog, source, report) {
		source, _ = g.catalog.EmbeddedSource(id)
		report = g.report(source)
	}
	for _, finding := range report.Findings {
		if finding.Severity == SeverityError {
			return fmt.Errorf("%w: %s (line %d): %s", ErrBlocked, id, finding.Line, finding.Message)
		}
	}
	return nil
}

func (g *Gate) report(source Source) Report {
	digest := sha256.Sum256(source.Raw)
	key := source.ID + separator + source.Path
	g.mu.Lock()
	cached, found := g.reports[key]
	g.mu.Unlock()
	if found && cached.digest == digest {
		return cached.report
	}
	report := Validate(source.Raw)
	g.mu.Lock()
	g.reports[key] = gateEntry{digest: digest, report: report}
	g.mu.Unlock()
	return report
}
