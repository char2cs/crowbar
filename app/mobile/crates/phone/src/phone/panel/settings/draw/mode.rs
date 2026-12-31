use settings::LookChoice;
use sheet::{Choice, Control, Row, Scheme};
use ui::ThemeMode;

use crate::phone::panel::mode::{MODES, scheme_of};
use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::deed::Deed;

pub(in crate::phone::panel::settings) const MODE: &str = "root:mode";
const OPEN: &str = "open";

pub(super) fn row(drawing: &mut Drawing<'_>) -> Row {
    let look = LookChoice::read(drawing.source.settings.as_ref());
    let chosen = scheme_of(ThemeMode::named(look.mode.as_deref()));
    let control = Control::Segmented {
        id: drawing.offer((MODE, OPEN), Deed::Mode),
        label: "Appearance".to_owned(),
        choices: MODES.map(|(scheme, _)| choice(scheme)).into(),
        chosen: Some(named(chosen).0.to_owned()),
    };
    drawing.told(Row {
        controls: vec![control],
        ..piece::row(MODE, "")
    })
}

fn choice(scheme: Scheme) -> Choice {
    let (id, title) = named(scheme);
    Choice {
        id: id.to_owned(),
        title: title.to_owned(),
        detail: None,
        icon: None,
    }
}

const fn named(scheme: Scheme) -> (&'static str, &'static str) {
    match scheme {
        Scheme::Light => ("light", "Light"),
        Scheme::Dark => ("dark", "Dark"),
        Scheme::Auto => ("auto", "System"),
    }
}

pub(in crate::phone::panel::settings) fn mode_named(name: &str) -> Option<ThemeMode> {
    let mut modes = MODES.into_iter();
    let known = modes.find(|(scheme, _)| named(*scheme).0 == name);
    known.map(|(_, mode)| mode)
}

#[cfg(test)]
mod tests {
    use sheet::Value;

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    fn picked(choice: &str) -> Value {
        let choice = choice.to_owned();
        Value::Choice { choice }
    }

    #[test]
    fn a_look_is_stored_under_the_desktops_name() {
        let cases = [("dark", "dark"), ("light", "light"), ("auto", "system")];
        let mut room = Room::open(backend());
        for (choice, stored) in cases {
            room.set("root:mode/open", picked(choice));
            let look = LookChoice::read(&room.backend);
            assert_eq!(look.mode.as_deref(), Some(stored));
            let control = room.row(MODE).controls.remove(0);
            assert!(
                matches!(control, Control::Segmented { chosen: Some(chosen), .. } if chosen == choice)
            );
        }
    }
}
