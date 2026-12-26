use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::NumberRange;

const NUMBER_BOUND: f64 = 1e12;
const NUMBER_STEP: f64 = 0.01;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SettingKind {
    Boolean,
    String,
    Number,
    Path,
}

impl SettingKind {
    pub(super) fn control(self) -> Control {
        match self {
            Self::Boolean => Control::switch(),
            Self::String | Self::Path => Control::text("", ControlWidth::TextWide),
            Self::Number => Control::number(
                NumberRange::new(-NUMBER_BOUND, NUMBER_BOUND, NUMBER_STEP),
                ControlWidth::NumberCompact,
            ),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn drawn(control: &Control) -> &'static str {
        match control {
            Control::Switch { .. } => "switch",
            Control::Text { .. } => "text",
            Control::Number { .. } => "number",
            _ => "other",
        }
    }

    #[test]
    fn each_kind_draws_its_own_control() {
        let cases = [
            (SettingKind::Boolean, "switch"),
            (SettingKind::String, "text"),
            (SettingKind::Path, "text"),
            (SettingKind::Number, "number"),
        ];
        for (kind, expected) in cases {
            assert_eq!(drawn(&kind.control()), expected, "{kind:?}");
        }
    }
}
