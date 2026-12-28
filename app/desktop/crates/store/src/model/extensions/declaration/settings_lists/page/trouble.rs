use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::settings_lists::RESTART;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::reported::stopped_job_view::StoppedJobView;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(crate) fn trouble(row: &Row) -> Option<Record> {
    let stopped = row.stopped.iter().map(StoppedJobView::sentence);
    let mut told = failure(row).into_iter().chain(stopped);
    let record = Record::new(row.id.as_str(), told.next()?).status(Tone::Error);
    let record = told.map(Line::plain).fold(record, Record::line);
    let restarts = row.state == RunState::Crashed || !row.stopped.is_empty();
    let restart = restarts.then(|| RecordAction::text(RESTART, "Restart"));
    Some(restart.into_iter().fold(record, Record::action))
}

fn failure(row: &Row) -> Option<String> {
    let name = &row.name;
    let reason = row.last_error.as_deref().filter(|text| !text.is_empty());
    let what = match row.state {
        RunState::Crashed => format!("{name} crashed"),
        RunState::QueueFailed => format!("{name} could not be installed"),
        RunState::NeedsNewerCrowbar => format!("{name} needs a newer Crowbar"),
        RunState::Off | RunState::Unknown => reason.map(|_| format!("{name} is off"))?,
        RunState::Running | RunState::Idle => return reason.map(str::to_owned),
    };
    Some(match reason {
        Some(reason) => format!("{what}: {reason}"),
        None => what,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::row;

    type Case = (RunState, Option<&'static str>, Option<&'static str>, bool);

    const CASES: &[Case] = &[
        (RunState::Running, None, None, false),
        (RunState::Idle, None, None, false),
        (RunState::Off, None, None, false),
        (RunState::Running, Some("late"), Some("late"), false),
        (
            RunState::Off,
            Some("no space left"),
            Some("DW is off: no space left"),
            false,
        ),
        (RunState::Crashed, None, Some("DW crashed"), true),
        (
            RunState::Crashed,
            Some("out of memory"),
            Some("DW crashed: out of memory"),
            true,
        ),
        (
            RunState::QueueFailed,
            Some("bad package"),
            Some("DW could not be installed: bad package"),
            false,
        ),
        (
            RunState::NeedsNewerCrowbar,
            None,
            Some("DW needs a newer Crowbar"),
            false,
        ),
    ];

    #[test]
    fn only_a_failing_extension_is_in_trouble_and_only_a_crashed_one_restarts() {
        for &(state, reason, told, restarts) in CASES {
            let mut extension = row("dw", state);
            extension.last_error = reason.map(str::to_owned);
            let shown = trouble(&extension);
            let action = shown.as_ref().and_then(Record::offered_action);
            assert_eq!(
                shown.as_ref().map(Record::title),
                told,
                "{state:?} {reason:?}"
            );
            assert_eq!(action.is_some(), restarts, "{state:?} {reason:?}");
        }
    }

    #[test]
    fn each_job_that_was_switched_off_is_named_and_a_restart_offered_while_the_rest_stays_on() {
        let job = |name: &str| StoppedJobView {
            name: name.to_owned(),
            reason: "out of CPU time".to_owned(),
        };
        let mut extension = row("git", RunState::Running);
        extension.stopped = vec![job("one"), job("two")];
        let shown = trouble(&extension).unwrap();
        let lines: Vec<&str> = shown.lines().iter().map(Line::text).collect();
        assert_eq!(
            (shown.title(), lines),
            (
                "Switched off after crashing 3 times: one (out of CPU time)",
                vec!["Switched off after crashing 3 times: two (out of CPU time)"]
            )
        );
        assert_eq!(shown.status_tone(), Some(Tone::Error));
        assert_eq!(shown.offered_action().map(RecordAction::id), Some(RESTART));
    }
}
