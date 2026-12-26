use crate::display::floating::Tooltip;
use crate::foundation::{
    ClickTarget as _, HoverFill, Icon, IconName, Surface, Theme, focus_ring, radius,
};
use gpui::{
    AnyElement, App, ClickEvent, Div, ElementId, FocusHandle, InteractiveElement, IntoElement,
    MouseButton, ParentElement, RenderOnce, SharedString, StatefulInteractiveElement, Styled,
    Window, div, prelude::FluentBuilder as _, px,
};

const SIZE: f32 = 28.0;
const ICON: f32 = 16.0;

type ClickHandler = Box<dyn Fn(&ClickEvent, &mut Window, &mut App) + 'static>;

#[derive(IntoElement)]
pub struct IconButton {
    id: ElementId,
    icon: IconName,
    tooltip: Option<SharedString>,
    on_click: Option<ClickHandler>,
    focus: Option<FocusHandle>,
    glyph: Option<AnyElement>,
}

impl std::fmt::Debug for IconButton {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("IconButton")
            .field("id", &self.id)
            .field("icon", &self.icon)
            .finish_non_exhaustive()
    }
}

impl IconButton {
    pub fn new(
        id: impl Into<ElementId>,
        icon: IconName,
    ) -> Self {
        Self {
            id: id.into(),
            icon,
            tooltip: None,
            on_click: None,
            focus: None,
            glyph: None,
        }
    }

    #[must_use]
    pub fn glyph(
        mut self,
        glyph: impl IntoElement,
    ) -> Self {
        self.glyph = Some(glyph.into_any_element());
        self
    }

    #[must_use]
    pub fn tooltip(
        mut self,
        text: impl Into<SharedString>,
    ) -> Self {
        self.tooltip = Some(text.into());
        self
    }

    #[must_use]
    pub fn focus(
        mut self,
        focus: &FocusHandle,
    ) -> Self {
        self.focus = Some(focus.clone());
        self
    }

    #[must_use]
    pub fn on_click(
        mut self,
        handler: impl Fn(&ClickEvent, &mut Window, &mut App) + 'static,
    ) -> Self {
        self.on_click = Some(Box::new(handler));
        self
    }
}

impl RenderOnce for IconButton {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let glyph = self.glyph.unwrap_or_else(|| {
            let icon = Icon::new(self.icon).size(px(ICON));
            icon.color(palette.muted_foreground()).into_any_element()
        });
        let base = body(&self.id, glyph);
        let (id, ring, focus) = (self.id.clone(), focus_ring(palette), self.focus);
        let pressed = focus.clone();
        let rung = focus
            .as_ref()
            .is_some_and(|focus| crate::foundation::Modality::rings(focus, window, cx));
        let button = HoverFill::new(self.id, palette.sidebar_element_hover())
            .apply(base, (window, cx))
            .when_some(focus.as_ref(), InteractiveElement::track_focus)
            .when(rung, move |button| button.shadow(ring))
            .on_mouse_down(MouseButton::Left, move |_, window, cx| {
                window.prevent_default();
                cx.stop_propagation();
                take_keyboard(pressed.as_ref(), window, cx);
            });
        let button = match self.on_click {
            Some(handler) => button.on_click(handler),
            None => button,
        }
        .click_target();
        let Some(text) = self.tooltip else {
            return button.into_any_element();
        };
        tipped(Tooltip::new((id, "tip"), text, button), focus.as_ref())
    }
}

fn body(
    id: &ElementId,
    glyph: AnyElement,
) -> Div {
    let name = id.clone();
    div()
        .debug_selector(move || name.to_string())
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(SIZE))
        .rounded(radius::MD)
        .cursor_pointer()
        .child(glyph)
}

fn tipped(
    tooltip: Tooltip,
    focus: Option<&FocusHandle>,
) -> AnyElement {
    match focus {
        Some(focus) => tooltip.focused_by(focus).into_any_element(),
        None => tooltip.into_any_element(),
    }
}

fn take_keyboard(
    focus: Option<&FocusHandle>,
    window: &mut Window,
    cx: &mut App,
) {
    if let Some(focus) = focus {
        window.focus(focus, cx);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Context, IntoElement, Render, TestAppContext, Window, point, px};

    use super::*;

    struct Host {
        clicks: Rc<Cell<u32>>,
    }

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let clicks = Rc::clone(&self.clicks);
            IconButton::new("button", IconName::Plus)
                .on_click(move |_, _, _| clicks.set(clicks.get() + 1))
        }
    }

    struct Focusing {
        focus: FocusHandle,
    }

    impl Render for Focusing {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            IconButton::new("button", IconName::Gear).focus(&self.focus)
        }
    }

    #[gpui::test]
    fn a_press_puts_the_keyboard_on_a_focusable_button(cx: &mut TestAppContext) {
        cx.update(|cx| crate::init(cx).expect("ui installs"));
        let (view, cx) = cx.add_window_view(|_, cx| Focusing {
            focus: cx.focus_handle(),
        });
        cx.simulate_click(point(px(4.0), px(4.0)), gpui::Modifiers::none());
        let focused = view.update_in(cx, |view, window, _| view.focus.is_focused(window));
        assert!(
            focused,
            "the button holds the keyboard, as WebKit's does after a click"
        );
    }

    #[gpui::test]
    fn a_click_runs_the_handler(cx: &mut TestAppContext) {
        cx.update(|cx| crate::init(cx).expect("ui installs"));
        let clicks = Rc::new(Cell::new(0));
        let shared = Rc::clone(&clicks);
        let (_, cx) = cx.add_window_view(|_, _| Host { clicks: shared });
        cx.simulate_click(point(px(4.0), px(4.0)), gpui::Modifiers::none());
        assert_eq!(clicks.get(), 1);
    }

    struct Glyphed;

    impl Render for Glyphed {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let glyph = div().debug_selector(|| "own-glyph".into()).size(px(9.0));
            IconButton::new("button", IconName::Gear).glyph(glyph)
        }
    }

    #[gpui::test]
    fn a_glyph_is_drawn_in_the_icons_place(cx: &mut TestAppContext) {
        cx.update(|cx| crate::init(cx).expect("ui installs"));
        let (_, cx) = cx.add_window_view(|_, _| Glyphed);
        cx.run_until_parked();
        let glyph = cx.debug_bounds("own-glyph").expect("drawn");
        assert_eq!(glyph.center(), point(px(14.0), px(14.0)));
    }
}
