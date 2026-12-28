use settings::{
    Control, Fact, Line, Record, RecordFlag, ReviewItem, Row, Shortcut, ShortcutGroup, State,
};

use crate::screen::pages::shortcuts::row::chord_text;

const ON: &str = "on";
const OFF: &str = "off";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ShownRow {
    pub key: String,
    pub label: String,
    pub value: String,
}

impl ShownRow {
    pub(in crate::settings_view) fn of_setting(
        state: &State,
        row: &Row,
    ) -> Self {
        Self {
            key: row.key().as_str().to_owned(),
            label: row.label().to_owned(),
            value: value_of(state, row),
        }
    }

    pub(in crate::settings_view) fn of_record(record: &Record) -> Vec<Self> {
        let tags = record.tags().iter().cloned();
        let said: Vec<String> = tags.chain(record.lines().iter().map(Line::told)).collect();
        let row = Self {
            key: record.id().to_owned(),
            label: record.title().to_owned(),
            value: said.join("\n"),
        };
        let flags = record.flags().iter();
        std::iter::once(row)
            .chain(flags.map(|flag| Self::of_flag(record.id(), flag)))
            .collect()
    }

    pub(in crate::settings_view) fn of_flag(
        record: &str,
        flag: &RecordFlag,
    ) -> Self {
        Self {
            key: format!("{record}.{}", flag.id()),
            label: flag.label().to_owned(),
            value: position(flag).to_owned(),
        }
    }

    pub(in crate::settings_view) fn of_fact(fact: &Fact) -> Self {
        let notes = fact.notes().iter().map(Line::told);
        let said: Vec<String> = std::iter::once(fact.value().told()).chain(notes).collect();
        Self {
            key: fact.label().to_owned(),
            label: fact.label().to_owned(),
            value: said.join("\n"),
        }
    }

    pub(in crate::settings_view) fn of_line(line: &Line) -> Self {
        Self {
            key: String::new(),
            label: String::new(),
            value: line.told(),
        }
    }

    pub(in crate::settings_view) fn of_item(
        heading: &str,
        item: ReviewItem,
    ) -> Self {
        Self {
            key: heading.to_owned(),
            label: item.title.told(),
            value: item.text.unwrap_or_default(),
        }
    }

    pub(in crate::settings_view) fn of_shortcut(
        state: &State,
        (group, shortcut): (&ShortcutGroup, &Shortcut),
    ) -> Self {
        let (chord, _) = state.chord(group, shortcut);
        Self {
            key: shortcut.command().to_owned(),
            label: shortcut.label().to_owned(),
            value: chord_text(state, (shortcut.command(), chord.as_ref())).to_string(),
        }
    }
}

fn position(flag: &RecordFlag) -> &'static str {
    if flag.is_on() {
        return ON;
    }
    OFF
}

fn value_of(
    state: &State,
    row: &Row,
) -> String {
    match row.control() {
        Control::Switch { .. } if state.switch_on(row) => ON.to_owned(),
        Control::Switch { .. } => OFF.to_owned(),
        Control::Select { .. } | Control::Segmented { .. } => state
            .selected_index(row)
            .and_then(|index| {
                state
                    .choices(row)
                    .get(index)
                    .map(|choice| choice.label().to_owned())
            })
            .unwrap_or_default(),
        _ => state.field_text(row),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::interaction::Intent;
    use crate::settings_view::SettingsView;
    use crate::test_support::{inspect, open, row, run};

    #[gpui::test]
    fn a_switch_reports_on_or_off_and_a_select_the_label_of_its_choice(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "general");
        let before = inspect(&harness, cx, SettingsView::shown);
        let (label, scope) = value_in(&before, "tabListScope").unwrap();
        assert_eq!(label, "Tab list");
        assert!(!scope.is_empty(), "the select shows its choice");
        let (_, follows) = value_in(&before, "sidebarFollowsFocus").unwrap();
        run(&harness, Intent::Toggle(row("sidebarFollowsFocus")), cx);
        let after = inspect(&harness, cx, SettingsView::shown);
        let (_, toggled) = value_in(&after, "sidebarFollowsFocus").unwrap();
        let sides = [follows.as_str(), toggled.as_str()];
        assert!(sides == [ON, OFF] || sides == [OFF, ON], "{sides:?}");
    }

    fn value_in(
        shown: &crate::settings_view::Shown,
        key: &str,
    ) -> Option<(String, String)> {
        shown
            .rows
            .iter()
            .find(|row| row.key == key)
            .map(|row| (row.label.clone(), row.value.clone()))
    }
}
