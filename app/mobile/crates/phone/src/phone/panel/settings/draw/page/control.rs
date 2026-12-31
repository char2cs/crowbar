use settings::{ButtonSpec, NumberRange};
use sheet::{Button, Choice, Control, Role};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::opened::deed::Deed;

const VALUE: &str = "value";

pub(super) fn control(
    drawing: &mut Drawing<'_>,
    id: &str,
    row: &settings::Row,
) -> Option<Control> {
    let state = drawing.state;
    let label = row.label().to_owned();
    let is_enabled = state.row_enabled(row);
    match row.control() {
        settings::Control::Switch { .. } => Some(Control::Switch {
            id: offer(drawing, id, row),
            label,
            on: state.switch_on(row),
            enabled: is_enabled,
        }),
        settings::Control::Button(spec) => button(drawing, id, spec),
        settings::Control::Readout { .. } => readout(state.field_text(row)),
        settings::Control::Select { .. } | settings::Control::Segmented { .. } => {
            choosing(drawing, id, row)
        },
        _ if !is_enabled => readout(state.field_text(row)),
        settings::Control::Number { range, .. } => {
            let value = range.parse(&state.field_text(row))?;
            Some(number((offer(drawing, id, row), label), value, range))
        },
        settings::Control::Text { placeholder, .. } => Some(Control::Text {
            id: offer(drawing, id, row),
            label,
            text: state.field_text(row),
            placeholder: Some(placeholder.clone()),
        }),
        settings::Control::TextList { placeholder, .. } => Some(Control::Texts {
            id: offer(drawing, id, row),
            label,
            texts: texts(&state.field_text(row)),
            placeholder: Some(placeholder.clone()),
        }),
    }
}

fn offer(
    drawing: &mut Drawing<'_>,
    id: &str,
    row: &settings::Row,
) -> String {
    drawing.offer((id, VALUE), Deed::Row(Box::new(row.clone())))
}

fn readout(text: String) -> Option<Control> {
    (!text.is_empty()).then_some(Control::Readout { text })
}

fn texts(field: &str) -> Vec<String> {
    let items = field.split(',').map(str::trim);
    let items = items.filter(|item| !item.is_empty());
    items.map(str::to_owned).collect()
}

fn number(
    (id, label): (String, String),
    value: f64,
    range: &NumberRange,
) -> Control {
    Control::Number {
        id,
        label,
        value,
        least: range.min(),
        most: range.max(),
        step: range.step(),
    }
}

fn choosing(
    drawing: &mut Drawing<'_>,
    id: &str,
    row: &settings::Row,
) -> Option<Control> {
    let state = drawing.state;
    let listed = state.choices(row);
    let chosen = state
        .selected_index(row)
        .and_then(|index| listed.get(index));
    if !state.row_enabled(row) {
        return readout(chosen.map_or_default(|chosen| chosen.label().to_owned()));
    }
    let (id, label) = (offer(drawing, id, row), row.label().to_owned());
    let chosen = chosen.map(|chosen| chosen.value().to_owned());
    let choices = listed.iter().map(choice).collect();
    Some(match row.control() {
        settings::Control::Segmented { .. } => Control::Segmented {
            id,
            label,
            choices,
            chosen,
        },
        _ => Control::Select {
            id,
            label,
            choices,
            chosen,
        },
    })
}

fn choice(choice: &settings::Choice) -> Choice {
    Choice {
        id: choice.value().to_owned(),
        title: choice.label().to_owned(),
        detail: None,
        icon: None,
    }
}

fn button(
    drawing: &mut Drawing<'_>,
    id: &str,
    spec: &ButtonSpec,
) -> Option<Control> {
    if !drawing.state.button_visible(spec) {
        return None;
    }
    let deed = Deed::Button(Box::new(spec.clone()));
    let button = Button {
        id: drawing.offer((id, VALUE), deed),
        title: spec.label().to_owned(),
        role: Role::Plain,
        enabled: drawing.state.button_enabled(spec),
    };
    Some(Control::Button { button })
}

#[cfg(test)]
mod tests {
    use settings::{Key, Read as _};
    use sheet::{Row, Value};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend_with, values};

    fn text(text: &str) -> Value {
        Value::Text { text: text.into() }
    }

    fn choice(choice: &str) -> Value {
        Value::Choice {
            choice: choice.into(),
        }
    }

    #[test]
    fn each_control_writes_the_setting_it_shows() {
        type Case = (&'static str, &'static str, Value, settings::Value);
        let on = Value::Switch { on: true };
        let size = Value::Number { number: 16.5 };
        let line = Value::Number { number: 1.1 };
        let two = ["*.log", "dist"].map(str::to_owned).to_vec();
        let texts = Value::Texts { texts: two.clone() };
        let cases: [Case; 6] = [
            ("general", "buildReadout", on, settings::Value::Bool(true)),
            (
                "appearance",
                "uiFontFamily",
                choice("Instrument Serif"),
                "Instrument Serif".into(),
            ),
            ("appearance", "uiFontSize", size, 16.5.into()),
            ("terminal", "terminalLineHeight", line, 1.1.into()),
            (
                "file-explorer",
                "hiddenFilePatterns",
                texts,
                settings::Value::List(two),
            ),
            (
                "providers",
                "defaultPermissionLevel",
                choice("trusted"),
                "trusted".into(),
            ),
        ];
        for (page, key, value, stored) in cases {
            let mut room = Room::open(backend_with(values()));
            room.press(&format!("root:{page}/open"));
            let before = room.row(&format!("row:{key}"));
            room.set(&format!("row:{key}/value"), value);
            assert_eq!(room.backend.get(&Key::new(key)), Some(stored), "{key}");
            assert_ne!(room.row(&format!("row:{key}")), before, "{key}");
        }
    }

    fn shown(row: &Row) -> (Option<&str>, bool) {
        let is_still = matches!(row.controls.as_slice(), [] | [Control::Readout { .. }]);
        (row.detail.as_deref(), is_still)
    }

    #[test]
    fn a_row_of_a_computer_that_has_not_answered_says_so() {
        let mut room = Room::open(backend_with(settings::Values::default()));
        room.press("root:providers/open");
        let row = room.row("row:defaultPermissionLevel");
        let (detail, is_still) = shown(&row);
        assert!(detail.is_some_and(|said| said.ends_with("Studio has not answered yet.")));
        assert!(is_still);
        assert_eq!(
            room.set("row:defaultPermissionLevel/value", text("trusted")),
            None
        );
        assert_eq!(room.backend.get(&Key::new("defaultPermissionLevel")), None);
    }

    #[test]
    fn a_list_of_words_is_read_from_its_field() {
        for (field, words) in [("", vec![]), ("a", vec!["a"]), ("a,  b, ", vec!["a", "b"])] {
            assert_eq!(texts(field), words, "{field:?}");
        }
    }
}
