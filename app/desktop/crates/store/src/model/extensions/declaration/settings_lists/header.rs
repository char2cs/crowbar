use settings::{Confirm, Line, Record, RecordAction, Tone};

use crate::extensions::declaration::settings_lists::overview::{identity, switch, update_line};
use crate::extensions::declaration::settings_lists::{REVIEW, UNINSTALL};
use crate::extensions::declaration::views::keychain::Keychain;
use crate::extensions::declaration::views::row::Row;

const BUNDLED: &str = "git";
const UNINSTALL_LABEL: &str = "Uninstall";
const LEFT_OUT_OF_HERMES: &str =
    "Not given to Hermes agents: Hermes takes at most 15 extensions with tools";

pub(crate) fn header(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), row.name.as_str()).line(Line::plain(identity(row)));
    let switch = (!row.unreviewed).then(|| switch(row));
    let waiting = row.update.is_waiting().then(|| update_line(row));
    let record = switch.into_iter().fold(record, Record::flag);
    let record = waiting.into_iter().fold(record, Record::update_waiting);
    let keychain = (row.keychain == Keychain::Needed)
        .then(|| Line::plain("Needs a keychain").toned(Tone::Warning));
    let record = keychain.into_iter().fold(record, Record::line);
    let hermes = row
        .hermes_left_out
        .then(|| Line::plain(LEFT_OUT_OF_HERMES).toned(Tone::Warning));
    let record = hermes.into_iter().fold(record, Record::line);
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
    if !row.reviewable() {
        return record;
    }
    record.action(RecordAction::new(REVIEW, "eye", "Review").labelled("Review"))
}

fn uninstall(row: &Row) -> RecordAction {
    let confirm = Confirm::new(
        format!("Uninstall {}?", row.name),
        "Its settings, stored data and secrets are deleted. This cannot be undone.",
        UNINSTALL_LABEL,
    );
    let action = RecordAction::new(UNINSTALL, "trash", UNINSTALL_LABEL)
        .labelled(UNINSTALL_LABEL)
        .confirm(confirm);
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
    use crate::extensions::runtime::lifecycle::state::waiting_update::WaitingUpdate;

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

    fn uninstall_asks_first_and_says_what_goes() {
        let record = header(&row("dw", RunState::Running)).remove(0);
        let action = record.offered_action().cloned();
        let expected = RecordAction::new(UNINSTALL, "trash", "Uninstall")
            .labelled("Uninstall")
            .confirm(Confirm::new(
                "Uninstall DW?",
                "Its settings, stored data and secrets are deleted. This cannot be undone.",
                "Uninstall",
            ))
            .disabled();
        assert_eq!(action, Some(expected));
    }

    fn keychain_lines(needs_one: &Row) -> Vec<String> {
        let record = header(needs_one).remove(0);
        let lines = record.lines().iter().skip(1);
        lines.map(|line| line.text().to_owned()).collect()
    }

    fn an_extension_that_needs_a_keychain_is_warned_about() {
        let needing = Row {
            keychain: Keychain::Needed,
            ..row("dw", RunState::Running)
        };
        let found = [needing, row("dw", RunState::Running)].map(|row| keychain_lines(&row));
        assert_eq!(found, [vec!["Needs a keychain".to_owned()], Vec::new()]);
    }

    fn an_extension_left_out_of_hermes_is_warned_about() {
        let left = Row {
            hermes_left_out: true,
            ..row("dw", RunState::Running)
        };
        let record = header(&left).remove(0);
        let line = record.lines().last();
        assert_eq!(line.map(Line::text), Some(LEFT_OUT_OF_HERMES));
        assert_eq!(line.map(Line::tone), Some(Tone::Warning));
    }

    fn a_waiting_update_offers_review_and_keeps_the_switch() {
        let waiting = Row {
            update: WaitingUpdate::Reviewable { refused: None },
            ..row("dw", RunState::Running)
        };
        let record = header(&waiting).remove(0);
        let offered: Vec<&str> = record
            .offered_actions()
            .iter()
            .map(RecordAction::id)
            .collect();
        assert_eq!(offered, ["review", "uninstall"]);
        assert_eq!(record.flags().len(), 1);
    }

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

    const CASES: [fn(); 6] = [
        uninstall_asks_first_and_says_what_goes,
        an_extension_left_out_of_hermes_is_warned_about,
        a_waiting_update_offers_review_and_keeps_the_switch,
        uninstall_is_absent_for_git_and_disabled_while_an_extension_is_on,
        an_extension_that_needs_a_keychain_is_warned_about,
        an_unreviewed_extension_offers_review_and_uninstall_in_place_of_the_switch,
    ];

    #[test]
    fn the_header_offers_and_warns_as_the_extension_stands() {
        for case in CASES {
            case();
        }
    }
}
