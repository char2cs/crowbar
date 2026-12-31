use settings::{Record, RecordAction};
use sheet::{Button, Control, Entry, Group, Icon, Role};
use ui::IconName;

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece::{self, glyph};
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::record_name::RecordName;

const RENAME: &str = "rename";

type Place<'a> = (&'a RecordName, &'a str);
type Offered<'a> = (&'a Record, &'a [RecordAction]);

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
        ..piece::button((id, action.name()), role(action))
    };
    Control::Button { button }
}

pub(super) fn menu(
    drawing: &mut Drawing<'_>,
    place: Place<'_>,
    (record, shown): Offered<'_>,
) -> Vec<Group<Entry>> {
    let rename = record
        .is_renamable()
        .then(|| rename(drawing, place, record.title()));
    let actions = record.held_actions().iter().chain(shown);
    let actions = actions.map(|action| entry(drawing, place, action));
    let entries: Vec<Entry> = rename.into_iter().chain(actions).collect();
    let group = (!entries.is_empty()).then_some(Group {
        title: None,
        entries,
    });
    group.into_iter().collect()
}

fn rename(
    drawing: &mut Drawing<'_>,
    (name, row): Place<'_>,
    before: &str,
) -> Entry {
    let deed = Deed::Rename(name.clone(), before.to_owned());
    let id = drawing.offer((row, RENAME), deed);
    Entry {
        icon: Some(Icon::of(IconName::PencilSimple)),
        ..piece::entry((id, "Rename\u{2026}"))
    }
}

fn entry(
    drawing: &mut Drawing<'_>,
    place: Place<'_>,
    action: &RecordAction,
) -> Entry {
    let id = offer(drawing, place, action);
    Entry {
        detail: action.disabled_reason().map(str::to_owned),
        icon: action.icon().and_then(glyph),
        role: role(action),
        enabled: action.disabled_reason().is_none(),
        ..piece::entry((id, action.name()))
    }
}

fn offer(
    drawing: &mut Drawing<'_>,
    (name, row): Place<'_>,
    action: &RecordAction,
) -> String {
    let deed = Deed::Run(name.clone(), Box::new(action.clone()));
    drawing.offer((row, action.id()), deed)
}

fn role(action: &RecordAction) -> Role {
    action
        .confirmation()
        .map_or(Role::Plain, |_| Role::Dangerous)
}

#[cfg(test)]
mod tests {
    use settings::RecordCommand;
    use sheet::Answer;

    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn a_host_is_renamed_forgotten_and_called_again_from_its_menu() {
        type Case = (&'static str, Option<Option<&'static str>>, RecordCommand);
        let run = |action: &str| RecordCommand::Run {
            action: action.into(),
        };
        let rename = RecordCommand::Rename {
            to: "Garage".into(),
        };
        let cases: [Case; 3] = [
            ("rename", Some(Some("Garage")), rename),
            ("reconnect", None, run("reconnect")),
            ("revoke", Some(None), run("revoke")),
        ];
        for (action, asked, command) in cases {
            let mut room = Room::open(backend());
            room.press("root:host/open");
            let entries = room.row("hosts:box").menu.remove(0).entries;
            assert_eq!(entries.len(), 3);
            let entry = format!("hosts:box/{action}");
            let menu = "hosts:box".to_owned();
            room.panel.hear(&Answer::PickEntry { menu, entry });
            let is_run = room.backend.commands().len() == 1;
            assert_eq!(is_run, asked.is_none(), "{action} is asked first");
            asked.map(|text| room.answer("yes", text));
            let want = ("hosts".to_owned(), "box".to_owned(), command);
            assert_eq!(room.backend.commands(), [want], "{action}");
        }
    }
}
