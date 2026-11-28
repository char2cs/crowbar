use gpui::{Context, Div, InteractiveElement as _, ParentElement as _, Styled as _, div, px};
use ui::{IconName, IconWeight, ThemeMode};

use crate::controls::{ButtonState, PickerButton};
use crate::look::BUTTON_GAP;
use crate::picker_event::PickerEvent;
use crate::theme_picker::ThemePicker;

const TOP: f32 = 15.0;

type Choice = (ThemeMode, &'static str, (IconName, IconWeight));

const CHOICES: [Choice; 3] = [
    (
        ThemeMode::System,
        "theme-scheme-auto",
        (IconName::CircleHalf, IconWeight::Fill),
    ),
    (
        ThemeMode::Light,
        "theme-scheme-light",
        (IconName::Sun, IconWeight::Regular),
    ),
    (
        ThemeMode::Dark,
        "theme-scheme-dark",
        (IconName::Moon, IconWeight::Fill),
    ),
];

pub(super) fn scheme_bar(cx: &mut Context<'_, ThemePicker>) -> Div {
    let buttons = CHOICES.map(|choice| button(choice, cx));
    let row = div().flex().gap(px(BUTTON_GAP)).occlude().children(buttons);
    div()
        .absolute()
        .top(px(TOP))
        .left_0()
        .right_0()
        .flex()
        .justify_center()
        .child(row)
}

fn button(
    choice: Choice,
    cx: &mut Context<'_, ThemePicker>,
) -> PickerButton {
    let (mode, selector, icon) = choice;
    PickerButton::new(selector, icon, ButtonState::Ready)
        .on_press(cx.listener(move |_, _, _, cx| cx.emit(PickerEvent::Scheme(mode))))
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point, px};
    use gradient::SpaceTheme;

    use crate::look::Look;
    use crate::test_support::open;

    #[gpui::test]
    fn no_scheme_button_looks_chosen(cx: &mut TestAppContext) {
        let editor = open(cx, SpaceTheme::default());
        let accent = editor
            .window
            .update(|_, cx| Look::of(cx).palette().accent());
        let quads = editor.window.update(|window, _| window.painted_quads());
        let mut fills = quads.iter().filter_map(|quad| quad.background.as_solid());
        assert!(fills.all(|fill| fill != accent), "no highlight");
    }

    #[gpui::test]
    fn a_click_between_its_buttons_places_nothing(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let light = editor
            .window
            .debug_bounds("theme-scheme-light")
            .expect("light");
        let gap = point(light.right() + px(2.0), light.center().y);
        editor.window.simulate_click(gap, Modifiers::none());
        assert_eq!(editor.events(), [], "swallowed");
        let top = editor.in_field(171.0, 15.0).y;
        assert_eq!(light.origin.y, top, "fifteen down");
    }
}
