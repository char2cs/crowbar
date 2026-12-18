use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::settings_lists::RESTART;
use crate::extensions::declaration::settings_lists::overview::state_line;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(crate) fn activity(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), "State").line(state_line(row));
    let record = match (row.state, row.last_error.as_deref()) {
        (RunState::Crashed, _) => record
            .action(RecordAction::new(RESTART, "arrows-clockwise", "Restart").labelled("Restart")),
        (_, Some(error)) => record.line(Line::plain(error).toned(Tone::Error)),
        _ => record,
    };
    vec![record]
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::row;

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
