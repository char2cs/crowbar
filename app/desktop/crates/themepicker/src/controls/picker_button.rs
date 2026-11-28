use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, ClickEvent, CursorStyle, Div, InteractiveElement as _, IntoElement, ParentElement as _,
    RenderOnce, Stateful, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{HoverFill, Icon, IconName, IconWeight, radius};

use crate::controls::button_state::ButtonState;
use crate::look::{BUTTON_SIDE, HOVER_FILL, ICON_INK, ICON_SIDE, Look};

const DISABLED_OPACITY: f32 = 0.5;

type Press = Box<dyn Fn(&ClickEvent, &mut Window, &mut App)>;

#[derive(IntoElement)]
pub(crate) struct PickerButton {
    selector: &'static str,
    icon: (IconName, IconWeight),
    state: ButtonState,
    side: f32,
    cursor: Option<CursorStyle>,
    press: Option<Press>,
}

impl PickerButton {
    pub(crate) fn new(
        selector: &'static str,
        icon: (IconName, IconWeight),
        state: ButtonState,
    ) -> Self {
        Self {
            selector,
            icon,
            state,
            side: BUTTON_SIDE,
            cursor: None,
            press: None,
        }
    }

    pub(crate) fn side(
        mut self,
        side: f32,
    ) -> Self {
        self.side = side;
        self
    }

    pub(crate) fn in_flow(
        mut self,
        cursor: CursorStyle,
    ) -> Self {
        self.cursor = Some(cursor);
        self
    }

    pub(crate) fn on_press(
        mut self,
        press: impl Fn(&ClickEvent, &mut Window, &mut App) + 'static,
    ) -> Self {
        self.press = Some(Box::new(press));
        self
    }

    fn face(
        &self,
        look: &Look,
    ) -> Div {
        let (name, weight) = self.icon;
        let icon = Icon::new(name)
            .weight(weight)
            .size(px(ICON_SIDE))
            .color(look.tone(ICON_INK).into());
        let selector = self.selector;
        div()
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .size(px(self.side))
            .rounded(radius::SM)
            .debug_selector(move || selector.into())
            .child(icon)
    }
}

fn pressable(
    button: Stateful<Div>,
    (cursor, press): (Option<CursorStyle>, Option<Press>),
) -> Stateful<Div> {
    let button = match cursor {
        Some(cursor) => button.cursor(cursor),
        None => button.occlude(),
    };
    button.when_some(press, |button, press| button.on_click(press))
}

impl RenderOnce for PickerButton {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let look = Look::of(cx);
        let face = self.face(&look);
        match self.state {
            ButtonState::Disabled => face
                .opacity(DISABLED_OPACITY)
                .cursor_not_allowed()
                .id(self.selector)
                .occlude(),
            ButtonState::Chosen => pressable(
                face.bg(look.palette().accent()).id(self.selector),
                (self.cursor, self.press),
            ),
            ButtonState::Ready => {
                let hover = HoverFill::new(self.selector, look.tone(HOVER_FILL).into());
                let button = hover.apply(face, (window, cx));
                pressable(button, (self.cursor, self.press))
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Context, Modifiers, Render, TestAppContext, VisualTestContext};

    use super::*;

    struct Host {
        state: ButtonState,
        pressed: Rc<Cell<usize>>,
    }

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let pressed = Rc::clone(&self.pressed);
            let button =
                PickerButton::new("probe", (IconName::Plus, IconWeight::Regular), self.state);
            div().child(button.on_press(move |_, _, _| pressed.set(pressed.get() + 1)))
        }
    }

    fn presses(
        cx: &mut TestAppContext,
        state: ButtonState,
    ) -> (usize, f32) {
        let pressed = Rc::new(Cell::new(0));
        let heard = Rc::clone(&pressed);
        let (_, window): (_, &mut VisualTestContext) = cx.add_window_view(move |_, _| Host {
            state,
            pressed: heard,
        });
        let bounds = window.debug_bounds("probe").expect("a button");
        window.simulate_click(bounds.center(), Modifiers::none());
        (pressed.get(), f32::from(bounds.size.width))
    }

    #[gpui::test]
    fn only_a_disabled_button_ignores_a_press(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("fonts"));
        let cases = [
            (ButtonState::Ready, 1),
            (ButtonState::Chosen, 1),
            (ButtonState::Disabled, 0),
        ];
        for (state, expected) in cases {
            assert_eq!(presses(cx, state), (expected, 30.0), "{state:?}");
        }
    }
}
