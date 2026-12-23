use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::settings_lists::RESTART;
use crate::extensions::declaration::settings_lists::overview::state_line;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::status_line_view::StatusLineView;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(crate) fn activity(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), "State").line(state_line(row));
    let record = row.status.iter().map(reported).fold(record, Record::line);
    let record = match (row.state, row.last_error.as_deref()) {
        (RunState::Crashed, _) => record
            .action(RecordAction::new(RESTART, "arrows-clockwise", "Restart").labelled("Restart")),
        (_, Some(error)) => record.line(Line::plain(error).toned(Tone::Error)),
        _ => record,
    };
    vec![record]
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

    #[test]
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

    #[test]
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
}
