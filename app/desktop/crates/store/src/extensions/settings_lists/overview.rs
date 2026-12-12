use settings::{Line, Record, RecordAction, RecordFlag, Tone};

use crate::extensions::row::Row;
use crate::extensions::run_state::RunState;
use crate::extensions::settings_lists::{ENABLED, REVIEW};

pub(crate) fn overview(rows: &[Row]) -> Vec<Record> {
    rows.iter().map(entry).collect()
}

fn entry(row: &Row) -> Record {
    let record = Record::new(row.id.as_str(), row.name.as_str())
        .line(Line::plain(identity(row)))
        .line(state_line(row));
    let record = match row.unreviewed {
        true => record.action(RecordAction::new(REVIEW, "eye", "Review").labelled("Review")),
        false => record.flag(switch(row)),
    };
    match row.update_waiting {
        true => {
            record.update_waiting(Line::plain("Update waiting for review").toned(Tone::Pending))
        },
        false => record,
    }
}

pub(super) fn identity(row: &Row) -> String {
    let author = match row.author.is_empty() {
        true => "unknown author",
        false => row.author.as_str(),
    };
    format!("{} · {author}", row.version)
}

pub(super) fn state_line(row: &Row) -> Line {
    let reason = row.last_error.as_deref().unwrap_or_default();
    match row.state {
        RunState::Crashed => Line::plain(format!("Crashed: {reason}")).toned(Tone::Error),
        RunState::QueueFailed => Line::plain(format!("queue-failed: {reason}")).toned(Tone::Error),
        RunState::NeedsNewerCrowbar => Line::plain("Needs a newer Crowbar").toned(Tone::Warning),
        RunState::Backoff => Line::plain("Restarting").toned(Tone::Pending),
        RunState::Running | RunState::Idle => Line::plain("On").toned(Tone::Success),
        RunState::Off | RunState::Unknown => Line::plain("Off"),
    }
}

pub(super) fn switch(row: &Row) -> RecordFlag {
    let flag = RecordFlag::new(ENABLED, "On");
    match row.enabled() {
        true => flag.on(),
        false => flag,
    }
}
