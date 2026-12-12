use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::row::Row;
use crate::extensions::run_state::RunState;
use crate::extensions::settings_lists::RESTART;
use crate::extensions::settings_lists::overview::state_line;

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
