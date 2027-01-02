use settings::{Line, Record, RecordAction};
use sheet::{Entry, Group, Icon};
use ui::IconName;

use crate::phone::panel::host::errand::Errand;
use crate::phone::panel::piece;

const RENAME: &str = "rename";
const LINE: &str = " \u{b7} ";

pub(super) fn menu_of(record: &Record) -> Option<Group<Entry>> {
    let actions = actions(record);
    let actions = actions.map(|action| piece::action(action.id().to_owned(), action));
    let entries: Vec<Entry> = rename(record).into_iter().chain(actions).collect();
    (!entries.is_empty()).then(|| Group {
        title: heading(record),
        entries,
    })
}

pub(super) fn errand_of(entry: &str) -> Errand {
    match entry {
        RENAME => Errand::Rename,
        action => Errand::Run(action.to_owned()),
    }
}

pub(super) fn action_of<'a>(
    record: &'a Record,
    id: &str,
) -> Option<&'a RecordAction> {
    actions(record).find(|action| action.id() == id)
}

fn actions(record: &Record) -> impl Iterator<Item = &RecordAction> {
    record.held_actions().iter().chain(record.offered_actions())
}

fn heading(record: &Record) -> Option<String> {
    let lines: Vec<String> = record.lines().iter().map(Line::told).collect();
    (!lines.is_empty()).then(|| lines.join(LINE))
}

fn rename(record: &Record) -> Option<Entry> {
    record.is_renamable().then(|| Entry {
        icon: Some(Icon::of(IconName::PencilSimple)),
        ..piece::entry((RENAME.to_owned(), "Rename\u{2026}"))
    })
}

#[cfg(test)]
mod tests {
    use settings::Confirm;
    use sheet::Role;

    use super::*;

    #[test]
    fn a_menu_says_where_the_host_is_and_ends_with_its_removal() {
        let confirm = Confirm::new("Revoke Box?", "It forgets us.", "Revoke");
        let record = Record::new("box", "Box")
            .line(Line::plain("box:3737 \u{b7} Offline"))
            .renamable()
            .action(RecordAction::text("revoke", "Revoke").confirm(confirm))
            .held(RecordAction::text("reconnect", "Connect again"));
        let menu = menu_of(&record).unwrap();
        assert_eq!(menu.title.as_deref(), Some("box:3737 \u{b7} Offline"));
        let entries = menu.entries.iter();
        let told: Vec<_> = entries.map(|entry| (&*entry.title, entry.role)).collect();
        let want = [
            ("Rename\u{2026}", Role::Plain),
            ("Connect again", Role::Plain),
            ("Revoke", Role::Dangerous),
        ];
        assert_eq!(told, want);
    }

    #[test]
    fn a_host_that_offers_nothing_has_no_menu() {
        let record = Record::new("local", "Mac").line(Line::plain("This computer"));
        assert_eq!(menu_of(&record), None);
    }
}
