use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::settings_lists::RESTART;
use crate::extensions::declaration::settings_lists::overview::state_line;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::status_line_view::StatusLineView;
use crate::extensions::declaration::views::settings_page::stopped_job_view::StoppedJobView;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(crate) fn activity(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), "State").line(state_line(row));
    let record = row.status.iter().map(reported).fold(record, Record::line);
    let record = row
        .stopped
        .iter()
        .map(StoppedJobView::line)
        .fold(record, Record::line);
    let crashed = row.state == RunState::Crashed;
    let late = row.last_error.as_deref().filter(|_| !crashed);
    let record = late
        .map(|error| Line::plain(error).toned(Tone::Error))
        .into_iter()
        .fold(record, Record::line);
    let restart = (crashed || !row.stopped.is_empty()).then(restart);
    vec![restart.into_iter().fold(record, Record::action)]
}

fn restart() -> RecordAction {
    RecordAction::new(RESTART, "arrows-clockwise", "Restart").labelled("Restart")
}

fn reported(status: &StatusLineView) -> Line {
    Line::plain(status.text.as_str()).toned(status.tone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::row;

    fn status(
        tone: &str,
        text: &str,
    ) -> StatusLineView {
        StatusLineView {
            tone: tone.to_owned(),
            text: text.to_owned(),
        }
    }

    fn what_the_extension_reports_follows_its_state_in_the_daemons_tone() {
        let mut extension = row("git", RunState::Running);
        extension.status = vec![
            status("warning", "Not signed in"),
            status("neutral", "2 repositories"),
        ];
        extension.last_error = Some("late".to_owned());
        let shown = activity(&extension).remove(0);
        let lines: Vec<(&str, Tone)> = shown
            .lines()
            .iter()
            .map(|line| (line.text(), line.tone()))
            .collect();
        assert_eq!(
            lines,
            [
                ("On", Tone::Success),
                ("Not signed in", Tone::Warning),
                ("2 repositories", Tone::Neutral),
                ("late", Tone::Error),
            ]
        );
    }

    fn a_job_that_was_switched_off_is_named_and_a_restart_offered_while_the_rest_stays_on() {
        let mut extension = row("git", RunState::Running);
        extension.stopped = vec![StoppedJobView {
            name: "fs.changed in /one".to_owned(),
            reason: "out of CPU time".to_owned(),
        }];
        let shown = activity(&extension).remove(0);
        let lines: Vec<&str> = shown.lines().iter().map(Line::text).collect();
        assert_eq!(
            lines,
            [
                "On",
                "Switched off after crashing 3 times: fs.changed in /one (out of CPU time)"
            ]
        );
        assert_eq!(
            shown.offered_action().map(RecordAction::id),
            Some("restart")
        );
    }

    fn a_crashed_extension_offers_restart_and_a_failed_one_shows_its_error() {
        let crashed = activity(&row("dw", RunState::Crashed)).remove(0);
        assert_eq!(
            crashed.offered_action().map(RecordAction::id),
            Some("restart")
        );
        let mut failed = row("dw", RunState::Idle);
        failed.last_error = Some("no space".to_owned());
        let shown = activity(&failed).remove(0);
        assert!(shown.offered_action().is_none());
        assert_eq!(shown.lines().last().map(Line::text), Some("no space"));
        assert_eq!(activity(&row("dw", RunState::Idle))[0].lines().len(), 1);
    }

    const CASES: [fn(); 3] = [
        what_the_extension_reports_follows_its_state_in_the_daemons_tone,
        a_job_that_was_switched_off_is_named_and_a_restart_offered_while_the_rest_stays_on,
        a_crashed_extension_offers_restart_and_a_failed_one_shows_its_error,
    ];

    #[test]
    fn the_state_page_tells_how_an_extension_stands() {
        for case in CASES {
            case();
        }
    }
}
