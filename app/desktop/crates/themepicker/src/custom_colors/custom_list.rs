use gpui::{
    Context, CursorStyle, Div, FontWeight, InteractiveElement as _, ParentElement as _, Stateful,
    StatefulInteractiveElement as _, Styled as _, div, px,
};
use gradient::CustomColor;
use ui::{IconName, IconWeight, Pose, text_size};

use crate::controls::{ButtonState, PickerButton};
use crate::look::{Look, translucent};
use crate::theme_picker::{ThemePicker, clock};

const LIST_MARGIN: f32 = 15.0;
const ROW_PADDING: f32 = 5.0;
const DOT_SIDE: f32 = 20.0;
const DOT_RADIUS: f32 = 5.0;
const DOT_MARGIN: f32 = 10.0;
const REMOVE_SIDE: f32 = 20.0;

impl ThemePicker {
    pub(super) fn custom_list(
        &self,
        look: &Look,
        cx: &mut Context<'_, Self>,
    ) -> Option<Stateful<Div>> {
        let clock = clock(cx);
        let colors = self.theme.custom().iter().enumerate();
        let rows: Vec<_> = colors
            .map(|(row, color)| {
                let shown = self.custom.reveal(row, clock);
                custom_row(row, cx)
                    .child(dot(color, look))
                    .child(label(color))
                    .child(remove(row, shown, cx))
            })
            .collect();
        (!rows.is_empty()).then(|| scrolling(rows))
    }
}

fn scrolling(rows: Vec<Stateful<Div>>) -> Stateful<Div> {
    div()
        .id("theme-custom-list")
        .flex()
        .flex_col()
        .mt(px(LIST_MARGIN))
        .min_h(px(DOT_SIDE + 2.0 * ROW_PADDING))
        .overflow_y_scroll()
        .debug_selector(|| "theme-custom-list".into())
        .children(rows)
}

fn custom_row(
    row: usize,
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let hover = cx.listener(move |picker: &mut ThemePicker, over, _, cx| {
        picker.hover_custom(row, Pose::from(*over), cx);
    });
    div()
        .id(("theme-custom-row", row))
        .flex()
        .items_center()
        .p(px(ROW_PADDING))
        .on_hover(hover)
        .debug_selector(move || format!("theme-custom-row-{row}"))
}

fn label(color: &CustomColor) -> Div {
    div()
        .text_size(text_size::XS)
        .font_weight(FontWeight::SEMIBOLD)
        .child(color.label().to_owned())
}

fn dot(
    color: &CustomColor,
    look: &Look,
) -> Div {
    div()
        .flex_none()
        .size(px(DOT_SIDE))
        .mr(px(DOT_MARGIN))
        .rounded(px(DOT_RADIUS))
        .border_1()
        .border_color(look.palette().border())
        .bg(translucent(color.color()))
}

fn remove(
    row: usize,
    shown: f32,
    cx: &mut Context<'_, ThemePicker>,
) -> Div {
    let icon = (IconName::X, IconWeight::Regular);
    let button = PickerButton::new("theme-custom-remove", icon, ButtonState::Ready)
        .side(REMOVE_SIDE)
        .in_flow(CursorStyle::Arrow)
        .on_press(cx.listener(move |picker, _, _, cx| picker.remove_custom(row, cx)));
    div()
        .ml_auto()
        .opacity(shown)
        .debug_selector(move || format!("theme-custom-remove-{row}"))
        .child(button)
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};
    use gradient::{CustomColor, SpaceTheme};

    use crate::test_support::open;
    use crate::theme_picker::clock;

    #[gpui::test]
    fn the_row_stays_revealed_while_the_pointer_is_on_its_button(cx: &mut TestAppContext) {
        let mut theme = SpaceTheme::default();
        theme.add_custom(CustomColor::parse("#112233", 1.0).expect("a colour"));
        let mut editor = open(cx, theme);
        let button = editor.center("theme-custom-remove-0");
        editor
            .window
            .simulate_mouse_move(button, None, Modifiers::none());
        editor.settle();
        let shown = editor.picker.read_with(editor.window, |picker, cx| {
            picker.custom.reveal(0, clock(cx))
        });
        assert!(shown > 0.99, "{shown}");
    }
}
