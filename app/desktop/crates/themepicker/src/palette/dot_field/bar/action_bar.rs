use gpui::{Context, Div, ParentElement as _, Styled as _, div, px};
use gradient::ColorStep;
use ui::IconName;

use crate::knob::knob_button::{ButtonState, PickerButton};
use crate::palette::look::BUTTON_GAP;
use crate::theme_picker::ThemePicker;

const BOTTOM: f32 = 12.0;

pub(in super::super) fn action_bar(
    colors: usize,
    cx: &mut Context<'_, ThemePicker>,
) -> Div {
    let buttons = ColorStep::ALL.map(|step| button(step, colors, cx));
    div()
        .absolute()
        .bottom(px(BOTTOM))
        .left_0()
        .right_0()
        .flex()
        .justify_center()
        .gap(px(BUTTON_GAP))
        .children(buttons)
}

fn button(
    step: ColorStep,
    colors: usize,
    cx: &mut Context<'_, ThemePicker>,
) -> PickerButton {
    let (selector, icon) = face(step);
    PickerButton::new(selector, icon, state(step, colors))
        .on_press(cx.listener(move |picker, _, _, cx| picker.change(|theme| step.apply(theme), cx)))
}

fn state(
    step: ColorStep,
    colors: usize,
) -> ButtonState {
    if step.is_possible(colors) {
        return ButtonState::Ready;
    }
    ButtonState::Disabled
}

fn face(step: ColorStep) -> (&'static str, IconName) {
    match step {
        ColorStep::Add => ("theme-add", IconName::Plus),
        ColorStep::Remove => ("theme-remove", IconName::Minus),
        ColorStep::Harmony => ("theme-harmony", IconName::ShareNetwork),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::{dots, open};

    #[gpui::test]
    fn the_row_sits_twelve_above_the_field_s_foot(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let field = editor.window.debug_bounds("theme-field").expect("a field");
        let add = editor.window.debug_bounds("theme-add").expect("add");
        let gap = f32::from(field.bottom() - add.bottom());
        assert!((gap - 12.0).abs() < 0.5, "{gap}");
        let remove = editor.center("theme-remove");
        let across = f32::from(remove.x - field.center().x);
        assert!(across.abs() < 0.5, "centred: {across}");
    }
}
