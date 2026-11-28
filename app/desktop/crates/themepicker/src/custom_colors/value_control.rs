use gpui::{App, AppContext as _, Entity};
use gradient::Rgb;
use ui::{TextInput, TextInputStyle};

use crate::custom_colors::color_entry::ColorEntry;

const CHOOSER_START: [u8; 3] = [0, 0, 0];
const HEX_PLACEHOLDER: &str = "#000000";

#[derive(Debug)]
pub(super) enum ValueControl {
    Chooser(Rgb),
    HexField(Entity<TextInput>),
}

impl ValueControl {
    pub(super) fn new(
        entry: ColorEntry,
        cx: &mut App,
    ) -> Self {
        match entry {
            ColorEntry::Chooser => Self::Chooser(Rgb::from(CHOOSER_START)),
            ColorEntry::HexField => Self::HexField(
                cx.new(|cx| TextInput::new(HEX_PLACEHOLDER, cx).style(TextInputStyle::Compact)),
            ),
        }
    }

    pub(super) fn field(&self) -> Option<&Entity<TextInput>> {
        match self {
            Self::Chooser(_) => None,
            Self::HexField(input) => Some(input),
        }
    }

    pub(super) fn text(
        &self,
        cx: &App,
    ) -> String {
        match self {
            Self::Chooser(color) => hex_of(*color),
            Self::HexField(input) => input.read(cx).text().to_owned(),
        }
    }

    pub(super) fn choose(
        &mut self,
        color: Rgb,
    ) {
        if let Self::Chooser(shown) = self {
            *shown = color;
        }
    }

    pub(super) fn reset(
        &mut self,
        cx: &mut App,
    ) {
        match self {
            Self::Chooser(shown) => *shown = Rgb::from(CHOOSER_START),
            Self::HexField(input) => input.update(cx, |input, cx| input.set_text("", cx)),
        }
    }
}

fn hex_of(color: Rgb) -> String {
    let [red, green, blue] = color.channels();
    format!("#{red:02x}{green:02x}{blue:02x}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_chosen_colour_reads_as_lowercase_hex() {
        const CASES: &[([u8; 3], &str)] = &[([0, 0, 0], "#000000"), ([255, 10, 171], "#ff0aab")];
        for &(channels, hex) in CASES {
            assert_eq!(hex_of(Rgb::from(channels)), hex);
        }
    }
}
