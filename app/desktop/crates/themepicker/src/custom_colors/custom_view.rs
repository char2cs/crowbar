use gpui::{
    AnyElement, Context, CursorStyle, Div, FontWeight, InteractiveElement as _, IntoElement,
    KeyDownEvent, ParentElement as _, Stateful, StatefulInteractiveElement as _, Styled as _, div,
    px, rgba,
};
use gradient::Rgb;
use ui::{IconName, IconWeight, radius, text_size};

use crate::controls::{ButtonState, PickerButton};
use crate::custom_colors::value_control::ValueControl;
use crate::look::{Look, color_of};
use crate::picker_event::PickerEvent;
use crate::theme_picker::ThemePicker;

const TITLE: &str = "Custom Color";
const TITLE_GAP: f32 = 5.0;
const VALUE_GAP: f32 = 6.0;
const SWATCH_HEIGHT: f32 = 23.0;
const SWATCH_FRAME: u32 = 0x8080_80ff;
const OPACITY_WIDTH: f32 = 50.0;

impl ThemePicker {
    pub(crate) fn custom_block(
        &mut self,
        look: &Look,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let title = div()
            .mb(px(TITLE_GAP))
            .text_size(text_size::XS)
            .font_weight(FontWeight::SEMIBOLD)
            .child(TITLE);
        div()
            .flex()
            .flex_col()
            .min_h_0()
            .debug_selector(|| "theme-custom".into())
            .child(title)
            .child(entry_row(self, cx))
            .children(self.custom_list(look, cx))
    }
}

fn entry_row(
    picker: &ThemePicker,
    cx: &mut Context<'_, ThemePicker>,
) -> Div {
    let value = div()
        .flex_1()
        .min_w_0()
        .mr(px(VALUE_GAP))
        .child(value_control(&picker.custom.value, cx));
    div()
        .flex()
        .items_center()
        .child(value)
        .child(opacity_field(picker, cx))
        .child(add_button(cx))
}

fn value_control(
    value: &ValueControl,
    cx: &mut Context<'_, ThemePicker>,
) -> AnyElement {
    match value {
        ValueControl::Chooser(color) => swatch(*color, cx).into_any_element(),
        ValueControl::HexField(input) => div()
            .debug_selector(|| "theme-custom-hex".into())
            .child(input.clone())
            .into_any_element(),
    }
}

fn swatch(
    color: Rgb,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let ask = cx.listener(move |_, _, _, cx| cx.emit(PickerEvent::ChooseColor(color)));
    div()
        .id("theme-custom-swatch")
        .w_full()
        .h(px(SWATCH_HEIGHT))
        .rounded(radius::SM)
        .border_1()
        .border_color(rgba(SWATCH_FRAME))
        .bg(color_of(color))
        .cursor_pointer()
        .debug_selector(|| "theme-custom-swatch".into())
        .on_click(ask)
}

fn opacity_field(
    picker: &ThemePicker,
    cx: &mut Context<'_, ThemePicker>,
) -> Div {
    let step = cx.listener(|picker: &mut ThemePicker, event: &KeyDownEvent, _, cx| {
        picker.step_opacity(&event.keystroke, cx);
    });
    div()
        .flex_none()
        .w(px(OPACITY_WIDTH))
        .on_key_down(step)
        .debug_selector(|| "theme-custom-opacity".into())
        .child(picker.custom.opacity.clone())
}

fn add_button(cx: &mut Context<'_, ThemePicker>) -> PickerButton {
    let icon = (IconName::Plus, IconWeight::Regular);
    PickerButton::new("theme-custom-add", icon, ButtonState::Ready)
        .in_flow(CursorStyle::PointingHand)
        .on_press(cx.listener(|picker, _, _, cx| picker.add_custom(cx)))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gradient::SpaceTheme;

    use crate::test_support::open;

    #[gpui::test]
    fn the_value_takes_what_the_50_wide_opacity_leaves(cx: &mut TestAppContext) {
        let editor = open(cx, SpaceTheme::default());
        let mut find = |selector| editor.window.debug_bounds(selector).expect(selector);
        let value = find("theme-custom-swatch");
        let opacity = find("theme-custom-opacity");
        let add = find("theme-custom-add");
        assert!(
            (f32::from(opacity.size.width) - 50.0).abs() < 0.5,
            "{opacity:?}"
        );
        assert!(
            (f32::from(opacity.left() - value.right()) - 6.0).abs() < 0.5,
            "{value:?}"
        );
        assert!(value.size.width > opacity.size.width * 4.0, "{value:?}");
        assert!(add.left() >= opacity.right(), "{add:?}");
    }
}
