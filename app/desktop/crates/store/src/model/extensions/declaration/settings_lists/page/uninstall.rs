use settings::{Confirm, Line, Record, RecordAction};

use crate::extensions::declaration::settings_lists::UNINSTALL;
use crate::extensions::declaration::views::row::Row;

const LABEL: &str = "Uninstall";

pub(crate) fn uninstall(
    row: &Row,
    host: &str,
) -> Option<Record> {
    if row.bundled {
        return None;
    }
    let what = format!("Removes it and all its data from {host}");
    Some(
        Record::new(row.id.as_str(), row.name.as_str())
            .line(Line::plain(what).wrapping())
            .action(action(row)),
    )
}

fn action(row: &Row) -> RecordAction {
    let confirm = Confirm::new(
        format!("Uninstall {}?", row.name),
        "Its settings, stored data and secrets are deleted. This cannot be undone.",
        LABEL,
    );
    let action = RecordAction::text(UNINSTALL, LABEL).confirm(confirm);
    if row.enabled() {
        return action.disabled_because("Turn it off first");
    }
    action
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::row;
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;

    fn recorded(record: &str) -> Row {
        let record = serde_json::from_str(record).unwrap();
        Row::of(&record, None, Vec::new(), None)
    }

    #[test]
    fn an_extension_that_came_with_crowbar_stays_and_any_other_goes_once_it_is_off() {
        let cases = [
            (
                r#"{"id":"dw","desired":"disabled","state":"off","bundled":true}"#,
                None,
            ),
            (
                r#"{"id":"git","desired":"enabled","state":"running","bundled":true}"#,
                None,
            ),
            (
                r#"{"id":"git","desired":"enabled","state":"running"}"#,
                Some(Some("Turn it off first")),
            ),
            (
                r#"{"id":"dw","desired":"disabled","state":"off"}"#,
                Some(None),
            ),
        ];
        for (listed, disabled) in cases {
            let record = uninstall(&recorded(listed), "this computer");
            let action = record.as_ref().and_then(Record::offered_action);
            let found = action.map(RecordAction::disabled_reason);
            assert_eq!(found, disabled, "{listed}");
        }
    }

    #[test]
    fn it_says_where_the_data_goes_from_and_asks_first() {
        let record = uninstall(&row("dw", RunState::Running), "this computer").unwrap();
        let line = record.lines().first().map(Line::text);
        let asked = record.offered_action().and_then(RecordAction::confirmation);
        let question = Confirm::new(
            "Uninstall DW?",
            "Its settings, stored data and secrets are deleted. This cannot be undone.",
            "Uninstall",
        );
        assert_eq!(record.title(), "DW");
        assert_eq!(line, Some("Removes it and all its data from this computer"));
        assert_eq!(asked, Some(&question));
    }
}
