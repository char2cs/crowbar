use gpui::{Context, Div, InteractiveElement as _, ParentElement as _, Styled as _, div, px};
use ui::{IconName, IconWeight, ThemeMode};

use crate::controls::{ButtonState, PickerButton};
use crate::look::BUTTON_GAP;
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

pub(super) fn scheme_bar(
    chosen: ThemeMode,
    cx: &mut Context<'_, ThemePicker>,
) -> Div {
    let buttons = CHOICES.map(|choice| button(choice, chosen, cx));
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
    chosen: ThemeMode,
    cx: &mut Context<'_, ThemePicker>,
) -> PickerButton {
    let (mode, selector, icon) = choice;
    let state = match mode {
        shown if shown == chosen => ButtonState::Chosen,
        _ => ButtonState::Ready,
    };
    PickerButton::new(selector, icon, state).on_press(
        cx.listener(move |picker: &mut ThemePicker, _, _, cx| picker.choose_scheme(mode, cx)),
    )
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point, px};
    use gradient::SpaceTheme;

    use crate::test_support::open;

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
