use settings::{Line, PageId, Record, RecordAction, RecordFlag, Tone};

use crate::extensions::declaration::settings_lists::{ENABLED, NEEDS_APPROVAL, REVIEW};
use crate::extensions::declaration::views::row::Row;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

const UNREVIEWED: &str = "Installed, not turned on. Review what it adds first.";

pub(crate) fn overview(rows: &[Row]) -> Vec<Record> {
    rows.iter().map(entry).collect()
}

fn entry(row: &Row) -> Record {
    let review = row
        .offers_update()
        .then(|| RecordAction::text(REVIEW, "Review"));
    let record =
        Record::new(row.id.as_str(), row.name.as_str()).opening(PageId::of_extension(&row.id));
    let record = said(row).into_iter().fold(record, Record::line);
    let record = review.into_iter().fold(record, Record::action);
    record.flag(switch(row))
}

fn said(row: &Row) -> Vec<Line> {
    let problems: Vec<Line> = problems(row).into_iter().map(Line::wrapping).collect();
    if !problems.is_empty() || row.description.is_empty() {
        return problems;
    }
    vec![Line::plain(row.description.as_str()).wrapping()]
}

fn problems(row: &Row) -> Vec<Line> {
    let stopped = row.stopped.iter().map(|job| warning(job.sentence()));
    let unreviewed = row.unreviewed.then(|| Line::plain(UNREVIEWED));
    let approval = row
        .lacks_approval()
        .then(|| warning(NEEDS_APPROVAL.to_owned()));
    failure(row)
        .into_iter()
        .chain(stopped)
        .chain(unreviewed)
        .chain(approval)
        .chain(update(row))
        .collect()
}

fn warning(text: String) -> Line {
    Line::plain(text).toned(Tone::Warning)
}

fn failure(row: &Row) -> Option<Line> {
    let reason = row.last_error.as_deref().filter(|text| !text.is_empty());
    let what = match row.state {
        RunState::Crashed => "Crashed",
        RunState::QueueFailed => "Could not be installed",
        RunState::NeedsNewerCrowbar => return Some(warning("Needs a newer Crowbar".to_owned())),
        RunState::Off | RunState::Unknown => reason.map(|_| "Off")?,
        RunState::Running | RunState::Idle => return None,
    };
    let text = reason.map_or_else(|| what.to_owned(), |reason| format!("{what}: {reason}"));
    Some(Line::plain(text).toned(Tone::Error))
}

fn update(row: &Row) -> Option<Line> {
    if !row.update.is_waiting() {
        return None;
    }
    let waiting = "Update waiting for review";
    Some(warning(match row.update.refusal() {
        Some(reason) => format!("{waiting}: {reason}"),
        None => waiting.to_owned(),
    }))
}

fn switch(row: &Row) -> RecordFlag {
    let flag = RecordFlag::new(ENABLED, "Enabled");
    if row.enabled() {
        return flag.on();
    }
    flag
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::permissions::grant_state::GrantState;
    use crate::extensions::declaration::settings_lists::test_support::{grant, reviewable, row};
    use crate::extensions::declaration::views::settings_page::reported::stopped_job_view::StoppedJobView;
    use crate::extensions::runtime::lifecycle::state::desired::Desired;

    struct Case {
        name: &'static str,
        arrange: fn(&mut Row),
        lines: &'static [(&'static str, Tone)],
        actions: &'static [&'static str],
    }

    const CASES: &[Case] = &[
        Case {
            name: "nothing to say",
            arrange: |_| {},
            lines: &[],
            actions: &[],
        },
        Case {
            name: "healthy",
            arrange: described,
            lines: &[("Branches and worktrees.", Tone::Neutral)],
            actions: &[],
        },
        Case {
            name: "crashed",
            arrange: crashed,
            lines: &[("Crashed: out of memory", Tone::Error)],
            actions: &[],
        },
        Case {
            name: "a package that did not install",
            arrange: uninstallable,
            lines: &[("Could not be installed: bad package", Tone::Error)],
            actions: &[],
        },
        Case {
            name: "off after a failure",
            arrange: refused_to_start,
            lines: &[("Off: no space left", Tone::Error)],
            actions: &[],
        },
        Case {
            name: "made for a newer Crowbar",
            arrange: too_new,
            lines: &[("Needs a newer Crowbar", Tone::Warning)],
            actions: &[],
        },
        Case {
            name: "a job switched off",
            arrange: stopped,
            lines: &[(
                "Switched off after crashing 3 times: fs.changed (trapped)",
                Tone::Warning,
            )],
            actions: &[],
        },
        Case {
            name: "asking for a permission",
            arrange: asking,
            lines: &[(NEEDS_APPROVAL, Tone::Warning)],
            actions: &[],
        },
        Case {
            name: "a permission taken back while it is on",
            arrange: revoked,
            lines: &[(NEEDS_APPROVAL, Tone::Warning)],
            actions: &[],
        },
        Case {
            name: "a permission taken back while it is off",
            arrange: revoked_and_off,
            lines: &[],
            actions: &[],
        },
        Case {
            name: "an update waiting",
            arrange: updating,
            lines: &[("Update waiting for review", Tone::Warning)],
            actions: &["review"],
        },
        Case {
            name: "an update refused",
            arrange: update_refused,
            lines: &[("Update waiting for review: no disk", Tone::Warning)],
            actions: &["review"],
        },
        Case {
            name: "not reviewed",
            arrange: unreviewed,
            lines: &[(UNREVIEWED, Tone::Neutral)],
            actions: &[],
        },
    ];

    fn described(row: &mut Row) {
        row.description = "Branches and worktrees.".to_owned();
    }

    fn crashed(row: &mut Row) {
        described(row);
        row.state = RunState::Crashed;
        row.last_error = Some("out of memory".to_owned());
    }

    fn uninstallable(row: &mut Row) {
        row.state = RunState::QueueFailed;
        row.last_error = Some("bad package".to_owned());
    }

    fn refused_to_start(row: &mut Row) {
        row.state = RunState::Off;
        row.last_error = Some("no space left".to_owned());
    }

    fn too_new(row: &mut Row) {
        described(row);
        row.state = RunState::NeedsNewerCrowbar;
    }

    fn stopped(row: &mut Row) {
        row.stopped = vec![StoppedJobView {
            name: "fs.changed".to_owned(),
            reason: "trapped".to_owned(),
        }];
    }

    fn asking(row: &mut Row) {
        described(row);
        row.grants = vec![
            grant("process:git", GrantState::Approved),
            grant("agents:start", GrantState::NeedsApproval),
        ];
    }

    fn revoked(row: &mut Row) {
        row.grants = vec![grant("mcp", GrantState::Revoked)];
    }

    fn revoked_and_off(row: &mut Row) {
        revoked(row);
        row.desired = Desired::Disabled;
        row.state = RunState::Off;
    }

    fn updating(row: &mut Row) {
        described(row);
        row.update = reviewable("2", None);
    }

    fn update_refused(row: &mut Row) {
        row.update = reviewable("2", Some("no disk"));
    }

    fn unreviewed(row: &mut Row) {
        asking(row);
        row.desired = Desired::Disabled;
        row.state = RunState::Off;
        row.unreviewed = true;
    }

    #[test]
    fn an_extension_says_what_it_is_or_what_is_wrong_with_it() {
        for case in CASES {
            let mut extension = row("dw", RunState::Running);
            (case.arrange)(&mut extension);
            let record = entry(&extension);
            let lines = record.lines().iter();
            let lines: Vec<(&str, Tone)> = lines.map(|line| (line.text(), line.tone())).collect();
            let actions = record.offered_actions().iter();
            let actions: Vec<&str> = actions.map(RecordAction::id).collect();
            assert_eq!(lines, case.lines, "{}", case.name);
            assert_eq!(actions, case.actions, "{}", case.name);
            assert_eq!(record.flags().len(), 1, "{}: a switch", case.name);
        }
    }

    #[test]
    fn every_problem_an_extension_has_is_told_and_its_row_opens_its_page() {
        let mut extension = row("dw", RunState::Running);
        crashed(&mut extension);
        asking(&mut extension);
        updating(&mut extension);
        let listed = overview(&[extension]);
        let lines: Vec<&str> = listed[0].lines().iter().map(Line::text).collect();
        assert_eq!(
            lines,
            [
                "Crashed: out of memory",
                NEEDS_APPROVAL,
                "Update waiting for review",
            ]
        );
        assert_eq!(listed[0].opens(), Some(&PageId::of_extension("dw")));
    }
}
