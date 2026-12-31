use sheet::{Button, Entry, Icon, Role, Row, Section, Tone};
use ui::IconName;

pub(super) fn glyph(stem: &str) -> Option<Icon> {
    let icon = IconName::named(stem);
    if icon.is_none() {
        tracing::warn!(stem, "the settings name an icon that is not there");
    }
    icon.map(Icon::of)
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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_stem_finds_its_icon() {
        const CASES: [(&str, Option<IconName>); 3] = [
            ("gear", Some(IconName::Gear)),
            ("pulse", Some(IconName::PulseDuotone)),
            ("nothing", None),
        ];
        for (stem, icon) in CASES {
            assert_eq!(glyph(stem), icon.map(Icon::of), "{stem}");
        }
    }
}
