use sheet::{Button, Entry, Icon, Role, Row, Section, Tone};

const JOINT: char = '-';

pub(super) fn glyph(stem: &str) -> Icon {
    Icon::Symbol {
        name: stem.split(JOINT).map(capital).collect(),
    }
}

pub(in crate::phone::panel::settings) fn button(
    (id, title): (String, &str),
    role: Role,
) -> Button {
    Button {
        id,
        title: title.to_owned(),
        role,
        enabled: true,
    }
}

pub(super) fn entry((id, title): (String, &str)) -> Entry {
    Entry {
        id,
        title: title.to_owned(),
        detail: None,
        icon: None,
        role: Role::Plain,
        enabled: true,
        groups: Vec::new(),
    }
}

pub(super) fn section(
    id: &str,
    rows: Vec<Row>,
) -> Section {
    Section {
        id: id.to_owned(),
        title: None,
        detail: None,
        columns: Vec::new(),
        rows,
        movable: false,
        loading: false,
    }
}

pub(super) fn row(
    id: &str,
    title: &str,
) -> Row {
    Row {
        id: id.to_owned(),
        title: title.to_owned(),
        detail: None,
        icon: None,
        tone: Tone::Neutral,
        controls: Vec::new(),
        menu: Vec::new(),
    }
}

fn capital(word: &str) -> String {
    let mut letters = word.chars();
    let first = letters.next().map(|letter| letter.to_ascii_uppercase());
    first.into_iter().chain(letters).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_stem_becomes_the_name_swift_looks_for() {
        for (stem, name) in [("gear", "Gear"), ("terminal-window", "TerminalWindow")] {
            let name = name.to_owned();
            assert_eq!(glyph(stem), Icon::Symbol { name });
        }
    }
}
