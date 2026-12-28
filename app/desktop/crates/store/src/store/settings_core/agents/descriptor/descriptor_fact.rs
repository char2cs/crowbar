use settings::{Fact, Line, Tone};

use crate::store::settings_core::agents::descriptor::descriptor_finding::DescriptorFinding;
use crate::store::settings_core::agents::descriptor::descriptor_report::{DescriptorReport, ERROR};

const USING_SHIPPED: &str = "Using the shipped descriptor.";

pub(crate) fn fact(
    report: &DescriptorReport,
    name: &str,
) -> Fact {
    let overridden = report.fell_back.is_on().then(|| Line::plain(USING_SHIPPED));
    let source = Some(report.source.as_str()).filter(|path| !path.is_empty());
    overridden
        .into_iter()
        .chain(source.map(Line::plain))
        .chain(report.findings.iter().flat_map(notes))
        .fold(Fact::new(name, verdict(report)), Fact::note)
}

fn verdict(report: &DescriptorReport) -> Line {
    if report.fell_back.is_on() {
        return Line::plain("Override refused").toned(Tone::Warning);
    }
    if report.errors() > 0 {
        return Line::plain("Blocked").toned(Tone::Error);
    }
    match report.warnings() {
        0 => Line::plain("OK"),
        1 => Line::plain("1 warning").toned(Tone::Warning),
        many => Line::plain(format!("{many} warnings")).toned(Tone::Warning),
    }
}

fn notes(finding: &DescriptorFinding) -> impl Iterator<Item = Line> + use<> {
    let told = Line::plain(finding_text(finding));
    let told = match finding.severity.as_str() {
        ERROR => told.toned(Tone::Error),
        _ => told,
    };
    let hint = Some(finding.hint.as_str()).filter(|hint| !hint.is_empty());
    let fix = hint.map(|hint| Line::plain(format!("Fix: {hint}")));
    std::iter::once(told).chain(fix)
}

pub(crate) fn finding_text(finding: &DescriptorFinding) -> String {
    let DescriptorFinding {
        rule,
        severity,
        message,
        ..
    } = finding;
    let place = Some(finding.path.as_str())
        .filter(|path| !path.is_empty())
        .unwrap_or("(document)");
    let at = Some(finding.line)
        .filter(|line| *line > 0)
        .map_or_else(|| place.to_owned(), |line| format!("{place}, line {line}"));
    format!("{at}: {message} ({severity} {rule})")
}

#[cfg(test)]
mod tests {
    use super::*;

    const ERROR: &str =
        r#"{"rule":"r","severity":"error","path":"a.b","line":3,"message":"m","hint":"h"}"#;
    const WARNING: &str =
        r#"{"rule":"r","severity":"warning","path":"models","line":12,"message":"unknown field"}"#;

    fn told(
        extra: &str,
        findings: &[&str],
    ) -> Fact {
        let findings = findings.join(",");
        let json = format!(r#"{{"id":"mine"{extra},"findings":[{findings}]}}"#);
        let report: DescriptorReport = serde_json::from_str(&json).unwrap();
        fact(&report, "Mine")
    }

    fn noted(
        value: Line,
        notes: Vec<Line>,
    ) -> Fact {
        notes.into_iter().fold(Fact::new("Mine", value), Fact::note)
    }

    #[test]
    fn a_descriptor_says_how_it_was_judged_with_its_file_and_findings_under_it() {
        let warned = Line::plain("models, line 12: unknown field (warning r)");
        let failed = Line::plain("a.b, line 3: m (error r)").toned(Tone::Error);
        let fix = Line::plain("Fix: h");
        let warning = |text: &str| Line::plain(text).toned(Tone::Warning);
        let blocked = Line::plain("Blocked").toned(Tone::Error);
        let cases = [
            (told("", &[]), noted(Line::plain("OK"), vec![])),
            (
                told("", &[WARNING]),
                noted(warning("1 warning"), vec![warned.clone()]),
            ),
            (
                told("", &[WARNING, WARNING]),
                noted(warning("2 warnings"), vec![warned.clone(), warned]),
            ),
            (
                told(r#","source":"/o.yaml""#, &[ERROR]),
                noted(
                    blocked,
                    vec![Line::plain("/o.yaml"), failed.clone(), fix.clone()],
                ),
            ),
            (
                told(r#","fellBack":true"#, &[ERROR]),
                noted(
                    warning("Override refused"),
                    vec![Line::plain(USING_SHIPPED), failed, fix],
                ),
            ),
        ];
        for (found, wanted) in cases {
            assert_eq!(found, wanted);
        }
    }

    #[test]
    fn a_finding_without_a_place_is_about_the_document() {
        let finding: DescriptorFinding =
            serde_json::from_str(r#"{"rule":"r","severity":"error","message":"m"}"#).unwrap();
        assert_eq!(finding_text(&finding), "(document): m (error r)");
    }
}
