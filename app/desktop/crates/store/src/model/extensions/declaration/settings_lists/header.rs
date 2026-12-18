use settings::{Line, Record, RecordAction};

use crate::extensions::declaration::settings_lists::overview::{identity, switch};
use crate::extensions::declaration::settings_lists::{REVIEW, UNINSTALL};
use crate::extensions::declaration::views::row::Row;

const BUNDLED: &str = "git";

pub(crate) fn header(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), row.name.as_str()).line(Line::plain(identity(row)));
    let switch = (!row.unreviewed).then(|| switch(row));
    let waiting = row
        .update_waiting
        .then(|| Line::plain("Update waiting for review"));
    let record = switch.into_iter().fold(record, Record::flag);
    let record = waiting.into_iter().fold(record, Record::update_waiting);
    vec![with_action(record, row)]
}

fn with_action(
    record: Record,
    row: &Row,
) -> Record {
    let record = with_review(record, row);
    if row.id == BUNDLED {
        return record;
    }
    record.action(uninstall(row))
}

fn with_review(
    record: Record,
    row: &Row,
) -> Record {
    if !row.unreviewed {
        return record;
    }
    record.action(RecordAction::new(REVIEW, "eye", "Review").labelled("Review"))
}

fn uninstall(row: &Row) -> RecordAction {
    let action = RecordAction::new(UNINSTALL, "trash", "Uninstall").labelled("Uninstall");
    if row.enabled() {
        return action.disabled();
    }
    action
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::row;
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;

    #[test]
    fn uninstall_is_absent_for_git_and_disabled_while_an_extension_is_on() {
        let mut off = row("dw", RunState::Off);
        off.desired = crate::extensions::runtime::lifecycle::state::desired::Desired::Disabled;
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

    #[test]
    fn an_unreviewed_extension_offers_review_and_uninstall_in_place_of_the_switch() {
        let mut waiting = row("dw", RunState::Off);
        waiting.desired = crate::extensions::runtime::lifecycle::state::desired::Desired::Disabled;
        waiting.unreviewed = true;
        let record = header(&waiting).remove(0);
        assert_eq!(
            record.offered_action().map(RecordAction::id),
            Some("review")
        );
        let offered: Vec<&str> = record
            .offered_actions()
            .iter()
            .map(RecordAction::id)
            .collect();
        assert_eq!(offered, ["review", "uninstall"]);
        assert!(!record.offered_actions()[1].is_disabled());
        assert_eq!(record.flags(), []);
    }
}
