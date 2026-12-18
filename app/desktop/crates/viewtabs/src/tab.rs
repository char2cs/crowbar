mod paint;
use paint::faded_label;
use paint::joined_outline;
use paint::shell_look;
use paint::strip_paint;
mod member;
use member::member_focus;
use member::member_icon;
use member::member_kind;
use member::member_strip;
use member::member_view;
mod tab_form;
mod tab_shell;
mod tab_view;

pub(crate) use joined_outline::FLARE;
pub use member_focus::MemberFocus;
pub use member_kind::MemberKind;
pub use member_view::MemberView;
pub(crate) use shell_look::ShellLook;
pub(crate) use tab_shell::{TabShell, joins_pane};
pub use tab_view::TabView;

use std::rc::Rc;

use gpui::{
    AnyElement, App, CursorStyle, ElementId, Hsla, InteractiveElement, IntoElement, MouseButton,
    ParentElement, StatefulInteractiveElement, Styled, Window, div, px,
};
use ui::{ClickTarget as _, Icon, IconName, radius};

const CLOSE: f32 = 18.0;
const CLOSE_GLYPH: f32 = 12.0;
const CLOSE_INSET: f32 = 6.0;
const PIN_GLYPH: f32 = 14.0;
const PIN_OPACITY: f32 = 0.6;

pub(crate) type CloseAction = Rc<dyn Fn(&mut Window, &mut App)>;

pub(crate) type MemberPress = Rc<dyn Fn(usize, &gpui::MouseDownEvent, &mut App)>;

type CloseInk = (Hsla, Hsla);

fn close_of(
    id: &ElementId,
    ink: CloseInk,
    (close, pin): (Option<CloseAction>, Option<Hsla>),
) -> AnyElement {
    if let Some(pin) = pin {
        return pin_face(id, pin).into_any_element();
    }
    match close {
        Some(close) => close_button(id, ink, close).into_any_element(),
        None => close_face(id, ink.0).into_any_element(),
    }
}

fn close_face(
    id: &ElementId,
    color: Hsla,
) -> gpui::Stateful<gpui::Div> {
    end_box(id, "close")
        .debug_selector(|| "tab-close".into())
        .text_color(color)
        .child(Icon::new(IconName::X).size(px(CLOSE_GLYPH)))
}

fn pin_face(
    id: &ElementId,
    color: Hsla,
) -> gpui::Stateful<gpui::Div> {
    end_box(id, "pin")
        .debug_selector(|| "tab-pin".into())
        .text_color(color.opacity(PIN_OPACITY))
        .child(Icon::new(IconName::PushPinFill).size(px(PIN_GLYPH)))
}

fn end_box(
    id: &ElementId,
    part: &'static str,
) -> gpui::Stateful<gpui::Div> {
    div()
        .id(ElementId::from((id.clone(), part)))
        .absolute()
        .right(px(CLOSE_INSET))
        .top(px(CLOSE_INSET))
        .size(px(CLOSE))
        .flex()
        .items_center()
        .justify_center()
        .rounded(radius::FULL)
}

fn close_button(
    id: &ElementId,
    (color, hover_fill): CloseInk,
    close: CloseAction,
) -> impl IntoElement {
    close_face(id, color)
        .cursor(CursorStyle::PointingHand)
        .hover(move |style| style.bg(hover_fill))
        .click_target()
        .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
        .on_click(move |_, window, cx| close(window, cx))
}

#[cfg(test)]
mod tests {
    use gpui::{Context, Render, TestAppContext, black};

    use super::*;

    struct Unclosable;

    impl Render for Unclosable {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let ink = (black(), black());
            div().child(close_of(&"tab".into(), ink, (None, None)))
        }
    }

    #[gpui::test]
    fn a_tab_with_nothing_to_close_still_shows_its_x(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (_, cx) = cx.add_window_view(|_, _| Unclosable);
        cx.run_until_parked();
        assert!(cx.debug_bounds("tab-close").is_some());
    }
}
