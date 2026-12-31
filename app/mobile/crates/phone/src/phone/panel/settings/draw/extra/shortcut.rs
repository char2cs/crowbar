use settings::{ChordSource, Shortcut, ShortcutGroup};
use sheet::{Control, Row, Section, Tone};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::deed::Deed;

const RESET: &str = "reset";

pub(in crate::phone::panel::settings::draw) fn section(
    drawing: &mut Drawing<'_>,
    id: &str,
    group: &ShortcutGroup,
) -> Section {
    let state = drawing.state;
    let shortcuts = state.shortcuts_on(group);
    let rows = shortcuts.map(|shortcut| row(drawing, group, shortcut));
    Section {
        title: Some(group.title().to_owned()),
        ..piece::section(id, rows.collect())
    }
}

fn row(
    drawing: &mut Drawing<'_>,
    group: &ShortcutGroup,
    shortcut: &Shortcut,
) -> Row {
    let state = drawing.state;
    let command = shortcut.command();
    let id = format!("shortcut:{command}");
    let (chord, source) = state.chord(group, shortcut);
    let conflicts = state.conflicts(group, shortcut);
    let warning = (!conflicts.is_empty()).then(|| conflicts.join(", "));
    let warning = warning.map(|bound| format!("Also bound to: {bound}"));
    let reset = (source == ChordSource::Custom).then(|| {
        let deed = Deed::ClearChord(command.to_owned());
        drawing.menu_of((&id, RESET, "Reset"), deed)
    });
    let text = state.chord_text(command, chord.as_ref());
    drawing.told(Row {
        tone: warning.as_ref().map_or(Tone::Neutral, |_| Tone::Warning),
        detail: warning,
        controls: vec![Control::Readout { text }],
        menu: reset.into_iter().collect(),
        ..piece::row(&id, shortcut.label())
    })
}

#[cfg(test)]
mod tests {
    use settings::{Client, Values};

    use crate::phone::panel::settings::test_support::{Room, backend_with};

    #[test]
    fn only_the_keys_this_app_hears_are_listed_and_an_own_one_goes_back() {
        let own = [("agent.newChat".to_owned(), "mod+y".to_owned())];
        let own = settings::Value::Map(own.into());
        let values = Values::default().with("keybindingUserOverrides", own);
        let shortcuts = vec!["agent.newChat".to_owned(), "tabs.closeActive".to_owned()];
        let client = Client::Touch { shortcuts };
        let mut room = Room::open_on(client, backend_with(values));
        room.press("root:keybindings/open");
        let keys = |room: &Room| {
            let rows = room.rows().into_iter();
            let rows = rows.filter(|row| row.id.starts_with("shortcut:"));
            rows.map(|row| (row.title, row.menu.len()))
                .collect::<Vec<_>>()
        };
        let named = |own| {
            [
                ("New chat".to_owned(), own),
                ("Close active tab".to_owned(), 0),
            ]
        };
        let (mut before, mut after) = (named(1), named(0));
        before.sort();
        after.sort();
        let mut found = keys(&room);
        found.sort();
        assert_eq!(found, before);
        let menu = "shortcut:agent.newChat".to_owned();
        let entry = format!("{menu}/reset");
        room.panel.hear(&sheet::Answer::PickEntry { menu, entry });
        let mut found = keys(&room);
        found.sort();
        assert_eq!(found, after);
    }
}
