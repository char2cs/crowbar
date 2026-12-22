package conform

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func LogAll(
	ctx context.Context,
	catalog report.Catalog,
	icons *svgicon.Validator,
) {
	reports, err := ValidateAll(catalog, icons)
	if err != nil {
		slog.WarnContext(ctx, "agent: validate descriptors", "err", err)
		return
	}
	for _, report := range reports {
		logReport(ctx, report)
	}
}

func logReport(
	ctx context.Context,
	report report.Summary,
) {
	if report.FellBack {
		slog.WarnContext(ctx, "agent: descriptor override refused; running the shipped descriptor",
			"provider", report.ID, "source", report.Source)
	}
	for _, finding := range report.Findings {
		level, message := findingLevel(report, finding)
		slog.Log(ctx, level, message, "provider", report.ID, "source", report.Source, "rule", finding.Rule,
			"path", finding.Path, "line", finding.Line, "finding", finding.Message, "hint", finding.Hint)
	}
}

func findingLevel(
	reportValue report.Summary,
	finding report.Finding,
) (
	level slog.Level,
	message string,
) {
	switch {
	case reportValue.FellBack && finding.Severity == report.SeverityError:
		return slog.LevelWarn, "agent: descriptor override refused"
	case finding.Severity == report.SeverityError:
		return slog.LevelError, "agent: descriptor blocked"
	}
	return slog.LevelWarn, "agent: descriptor warning"
}
