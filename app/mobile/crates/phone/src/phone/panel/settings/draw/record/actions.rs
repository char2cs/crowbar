use settings::RecordAction;
use sheet::{Button, Control, Entry, Group};

use crate::phone::panel::piece;
use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::record_name::RecordName;

type Place<'a> = (&'a RecordName, &'a str);

pub(super) fn buttons(
    drawing: &mut Drawing<'_>,
    place: Place<'_>,
    actions: &[RecordAction],
) -> Vec<Control> {
    actions
        .iter()
        .map(|action| button(drawing, place, action))
        .collect()
}

fn button(
    drawing: &mut Drawing<'_>,
    place: Place<'_>,
    action: &RecordAction,
) -> Control {
    let id = offer(drawing, place, action);
    let button = Button {
        enabled: action.disabled_reason().is_none(),
        ..piece::button((id, piece::word_of(action)), piece::role_of(action))
    };
    Control::Button { button }
}

pub(super) fn menu(
    drawing: &mut Drawing<'_>,
    place: Place<'_>,
    actions: &[RecordAction],
) -> Option<Group<Entry>> {
    let actions = actions.iter();
    let entries: Vec<Entry> = actions
        .map(|action| entry(drawing, place, action))
        .collect();
    (!entries.is_empty()).then_some(Group {
        title: None,
        entries,
    })
}

fn entry(
    drawing: &mut Drawing<'_>,
    place: Place<'_>,
    action: &RecordAction,
) -> Entry {
    piece::action(offer(drawing, place, action), action)
}

fn offer(
    drawing: &mut Drawing<'_>,
    (name, row): Place<'_>,
    action: &RecordAction,
) -> String {
    let deed = Deed::Run(name.clone(), Box::new(action.clone()));
    drawing.offer((row, action.id()), deed)
}

#[cfg(test)]
mod tests {
    use settings::{Confirm, PageId, Record, RecordAction, RecordCommand, Records};
    use sheet::{Answer, Control};

    use crate::phone::panel::settings::test_support::{Room, backend};

    fn notes() -> Record {
        let confirm = Confirm::new("Remove Notes?", "Its notes stay.", "Remove");
        Record::new("notes", "Notes")
            .opening(PageId::of_extension("notes"))
            .action(RecordAction::text("reload", "Reload"))
            .action(RecordAction::text("remove", "Remove").confirm(confirm))
    }

    #[test]
    fn an_icon_of_the_desktop_is_the_word_of_its_question() {
        let confirm = Confirm::new("Revoke iPhone?", "It needs a new code.", "Revoke");
        let revoke = RecordAction::new("revoke", "trash", "Revoke iPhone").confirm(confirm);
        let listed = Records::Ready(vec![Record::new("iphone", "iPhone").action(revoke)]);
        let mut room = Room::open(backend().with_records("devices", listed));
        room.press("root:devices/open");
        let row = room.row("devices:iphone");
        let Some(Control::Button { button }) = row.controls.first() else {
            panic!("a button: {row:?}");
        };
        assert_eq!((&*row.title, &*button.title), ("iPhone", "Revoke"));
    }

    #[test]
    fn what_a_row_has_no_room_for_is_in_its_menu_and_is_asked_first_where_it_must_be() {
        for (action, is_asked) in [("reload", false), ("remove", true)] {
            let listed = Records::Ready(vec![notes()]);
            let mut room = Room::open(backend().with_records("extensions", listed));
            room.press("root:extensions/open");
            let entries = room.row("extensions:notes").menu.remove(0).entries;
            assert_eq!(entries.len(), 2);
            let entry = format!("extensions:notes/{action}");
            let menu = "extensions:notes".to_owned();
            room.panel.hear(&Answer::PickEntry { menu, entry });
            let is_run = room.backend.commands().len() == 1;
            assert_eq!(is_run, !is_asked, "{action}");
            let _answered = is_asked.then(|| room.answer("yes"));
            let action = action.to_owned();
            let command = RecordCommand::Run { action };
            let want = ("extensions".to_owned(), "notes".to_owned(), command);
            assert_eq!(room.backend.commands(), [want]);
        }
    }
}
