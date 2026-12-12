use settings::{Line, Record, RecordAction};

use crate::extensions::row::Row;
use crate::extensions::settings_lists::UNINSTALL;
use crate::extensions::settings_lists::overview::{identity, switch};

const BUNDLED: &str = "git";

pub(crate) fn header(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), row.name.as_str()).line(Line::plain(identity(row)));
    let switch = (!row.unreviewed).then(|| switch(row));
    let waiting = row
        .update_waiting
        .then(|| Line::plain("Update waiting for review"));
    let record = switch.into_iter().fold(record, Record::flag);
    let record = waiting.into_iter().fold(record, Record::update_waiting);
    vec![with_uninstall(record, row)]
}

fn with_uninstall(
    record: Record,
    row: &Row,
) -> Record {
    if row.id == BUNDLED {
        return record;
    }
    let uninstall = RecordAction::new(UNINSTALL, "trash", "Uninstall").labelled("Uninstall");
    if row.enabled() {
        return record.action(uninstall.disabled());
    }
    record.action(uninstall)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::run_state::RunState;
    use crate::extensions::settings_lists::test_support::row;

    #[test]
    fn uninstall_is_absent_for_git_and_disabled_while_an_extension_is_on() {
        let mut off = row("dw", RunState::Off);
        off.desired = crate::extensions::desired::Desired::Disabled;
        let cases = [
            (row("git", RunState::Running), None),
            (row("dw", RunState::Running), Some(true)),
            (off, Some(false)),
        ];
        for (extension, disabled) in cases {
            let record = header(&extension).remove(0);
            let action = record.offered_action().map(RecordAction::is_disabled);
            assert_eq!(action, disabled, "{}", extension.id);
        }
    }
}
