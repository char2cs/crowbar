use settings::{Confirm, RecordAction};
use sheet::{Button, Entry, Icon, Role, Row, Section, Tone};
use ui::IconName;

pub(super) fn glyph(stem: &str) -> Option<Icon> {
    let icon = IconName::named(stem);
    if icon.is_none() {
        tracing::warn!(stem, "the settings name an icon that is not there");
    }
    icon.map(Icon::of)
}

pub(super) fn button(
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

pub(super) fn action(
    id: String,
    action: &RecordAction,
) -> Entry {
    Entry {
        detail: action.disabled_reason().map(str::to_owned),
        icon: action.icon().and_then(glyph),
        role: role_of(action),
        enabled: action.disabled_reason().is_none(),
        ..entry((id, word_of(action)))
    }
}

pub(super) fn word_of(action: &RecordAction) -> &str {
    let asked = action.confirmation().map(Confirm::action);
    action.label().or(asked).unwrap_or_else(|| action.name())
}

pub(super) fn role_of(action: &RecordAction) -> Role {
    action
        .confirmation()
        .map_or(Role::Plain, |_| Role::Dangerous)
}

pub(super) fn section(
    id: &str,
    rows: Vec<Row>,
) -> Section {
    Section {
        id: id.to_owned(),
        title: None,
        detail: None,
        chooser: None,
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
