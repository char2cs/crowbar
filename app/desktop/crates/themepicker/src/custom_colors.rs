mod color_entry;
mod custom_edits;
mod custom_list;
mod custom_view;
mod opacity_text;
mod row_reveal;
mod value_control;

pub use color_entry::ColorEntry;

use std::time::Instant;

use gpui::{App, AppContext as _, Entity};
use gradient::CustomColor;
use ui::{Motion, TextInput, TextInputStyle};

use opacity_text::opacity_of;
use row_reveal::RowReveal;
use value_control::ValueControl;

const FULL_OPACITY: &str = "1";

#[derive(Debug)]
pub(crate) struct CustomColors {
    value: ValueControl,
    opacity: Entity<TextInput>,
    reveal: RowReveal,
}

impl CustomColors {
    pub(crate) fn new(
        entry: ColorEntry,
        cx: &mut App,
    ) -> Self {
        let opacity = cx.new(|cx| TextInput::new("", cx).style(TextInputStyle::Compact));
        opacity.update(cx, |input, cx| input.set_text(FULL_OPACITY, cx));
        Self {
            value: ValueControl::new(entry, cx),
            opacity,
            reveal: RowReveal::default(),
        }
    }

    pub(crate) fn reveal(
        &self,
        row: usize,
        clock: (Instant, Motion),
    ) -> f32 {
        self.reveal.shown(row, clock)
    }

    pub(crate) fn is_running(
        &self,
        clock: (Instant, Motion),
    ) -> bool {
        self.reveal.is_running(clock)
    }

    fn entered(
        &self,
        cx: &App,
    ) -> Option<CustomColor> {
        let opacity = opacity_of(self.opacity.read(cx).text());
        CustomColor::parse(&self.value.text(cx), opacity)
    }

    fn reset(
        &mut self,
        cx: &mut App,
    ) {
        self.value.reset(cx);
        self.opacity
            .update(cx, |input, cx| input.set_text(FULL_OPACITY, cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};
    use gradient::{CustomColor, Rgb, SpaceTheme};

    use crate::custom_colors::ColorEntry;
    use crate::picker_event::PickerEvent;
    use crate::test_support::{Opened, open, open_with};
    use crate::theme_picker::clock;

    fn labels(editor: &Opened<'_>) -> Vec<String> {
        let theme = editor.theme();
        let labels = theme.custom().iter().map(CustomColor::label);
        labels.map(str::to_owned).collect()
    }

    fn answer(
        editor: &mut Opened<'_>,
        channels: [u8; 3],
    ) {
        editor.picker.update(editor.window, |picker, cx| {
            picker.set_chosen(Rgb::from(channels), cx);
        });
        editor.window.run_until_parked();
    }

    fn retype(
        editor: &mut Opened<'_>,
        field: &'static str,
        text: &str,
    ) {
        editor.click(field);
        editor.window.simulate_keystrokes("secondary-a backspace");
        editor.window.simulate_input(text);
    }

    fn saved(colors: &[&str]) -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        colors
            .iter()
            .filter_map(|color| CustomColor::parse(color, 1.0))
            .for_each(|color| theme.add_custom(color));
        theme
    }

    fn revealed(editor: &mut Opened<'_>) -> [bool; 2] {
        editor.settle();
        editor.picker.read_with(editor.window, |picker, cx| {
            [0, 1].map(|row| picker.custom.reveal(row, clock(cx)) > 0.5)
        })
    }

    #[gpui::test]
    fn the_swatch_asks_for_a_colour_and_shows_the_answer(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        editor.click("theme-custom-swatch");
        let black = PickerEvent::ChooseColor(Rgb::from([0, 0, 0]));
        assert_eq!(editor.events(), [black], "starts black");
        answer(&mut editor, [18, 52, 86]);
        assert_eq!(editor.events(), [], "an answer asks for nothing");
        editor.click("theme-custom-swatch");
        let shown = PickerEvent::ChooseColor(Rgb::from([18, 52, 86]));
        assert_eq!(editor.events(), [shown], "the swatch holds it");
    }

    #[gpui::test]
    fn add_stores_the_colour_with_its_opacity_and_resets_both(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        answer(&mut editor, [255, 0, 0]);
        retype(&mut editor, "theme-custom-opacity", ".5");
        editor.click("theme-custom-add");
        assert_eq!(labels(&editor), ["#ff000080"], "added");
        let changed = PickerEvent::Changed(editor.theme());
        assert_eq!(editor.events(), [changed], "told once");
        editor.click("theme-custom-add");
        assert_eq!(labels(&editor), ["#000000", "#ff000080"], "reset");
    }

    #[gpui::test]
    fn the_arrows_step_the_opacity_by_a_hundredth(cx: &mut TestAppContext) {
        const CASES: &[(&str, &str)] = &[
            ("down", "#000000FC"),
            ("up up", "#000000"),
            ("down down up", "#000000FC"),
        ];
        let mut editor = open(cx, SpaceTheme::default());
        for &(keys, label) in CASES {
            editor.click("theme-custom-opacity");
            editor.window.simulate_keystrokes(keys);
            editor.click("theme-custom-add");
            assert_eq!(
                labels(&editor).first().map(String::as_str),
                Some(label),
                "{keys}"
            );
        }
    }

    #[gpui::test]
    fn an_emptied_opacity_adds_a_clear_colour(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        retype(&mut editor, "theme-custom-opacity", "");
        editor.click("theme-custom-add");
        assert_eq!(labels(&editor), ["#00000000"]);
    }

    #[gpui::test]
    fn an_unreadable_hex_adds_nothing(cx: &mut TestAppContext) {
        let mut editor = open_with(cx, SpaceTheme::default(), ColorEntry::HexField);
        editor.click("theme-custom-add");
        retype(&mut editor, "theme-custom-hex", "red");
        editor.click("theme-custom-add");
        assert_eq!(editor.events(), [], "nothing to add");
        retype(&mut editor, "theme-custom-hex", "abc");
        editor.click("theme-custom-add");
        editor.click("theme-custom-add");
        assert_eq!(labels(&editor), ["#abc"], "added once, then emptied");
    }

    #[gpui::test]
    fn the_newest_colour_lists_first(cx: &mut TestAppContext) {
        let mut editor = open_with(cx, SpaceTheme::default(), ColorEntry::HexField);
        for color in ["#111111", "#222222"] {
            retype(&mut editor, "theme-custom-hex", color);
            editor.click("theme-custom-add");
        }
        assert_eq!(labels(&editor), ["#222222", "#111111"], "stored");
        let first = editor.center("theme-custom-row-0");
        let second = editor.center("theme-custom-row-1");
        assert!(first.y < second.y, "{first:?} {second:?}");
    }

    #[gpui::test]
    fn removing_a_row_drops_that_colour(cx: &mut TestAppContext) {
        let mut editor = open(cx, saved(&["#111111", "#222222", "#333333"]));
        editor.click("theme-custom-remove-1");
        assert_eq!(labels(&editor), ["#333333", "#111111"], "the middle one");
        assert_eq!(editor.events().len(), 1, "told once");
        let gone = editor.window.debug_bounds("theme-custom-row-2");
        assert!(gone.is_none(), "two rows");
    }

    #[gpui::test]
    fn the_remove_button_shows_only_on_the_hovered_row(cx: &mut TestAppContext) {
        let mut editor = open(cx, saved(&["#111111", "#222222"]));
        assert_eq!(revealed(&mut editor), [false, false], "hidden");
        let row = editor.center("theme-custom-row-1");
        editor
            .window
            .simulate_mouse_move(row, None, Modifiers::none());
        assert_eq!(revealed(&mut editor), [false, true], "hovered");
        let above = editor.center("theme-custom-add");
        editor
            .window
            .simulate_mouse_move(above, None, Modifiers::none());
        assert_eq!(revealed(&mut editor), [false, false], "left");
    }
}
