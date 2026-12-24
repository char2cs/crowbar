mod popover_handle;
pub(crate) mod state;

pub use popover_handle::PopoverHandle;

use std::rc::Rc;

use gpui::{
    AnyElement, App, ElementId, Entity, InteractiveElement, IntoElement, ParentElement, RenderOnce,
    StatefulInteractiveElement, Styled, Window, div, px,
};

use crate::display::floating::anchored::placement::Placement;
use crate::display::floating::anchored::popover::state::State;
use crate::display::floating::anchored::popup;
use crate::foundation::ClickTarget as _;
use crate::foundation::Surface;
use crate::foundation::Theme;
use crate::foundation::design::tokens::shadow;
use crate::foundation::design::tokens::space::radius;
use crate::foundation::opaque_debug;

const OFFSET: f32 = 4.0;
const PADDING: f32 = 16.0;
const SHADOW_ALPHA: f32 = 0.05;

type Content = Rc<dyn Fn(&mut Window, &mut App) -> AnyElement>;

#[derive(IntoElement)]
pub struct Popover {
    id: ElementId,
    trigger: AnyElement,
    content: Content,
    placement: Placement,
    handle: Option<PopoverHandle>,
}

impl Popover {
    pub fn new<E: IntoElement>(
        id: impl Into<ElementId>,
        trigger: impl IntoElement,
        content: impl Fn(&mut Window, &mut App) -> E + 'static,
    ) -> Self {
        Self {
            id: id.into(),
            trigger: trigger.into_any_element(),
            content: Rc::new(move |window, cx| content(window, cx).into_any_element()),
            placement: Placement::default(),
            handle: None,
        }
    }

    #[must_use]
    pub fn placement(
        mut self,
        placement: Placement,
    ) -> Self {
        self.placement = placement;
        self
    }

    #[must_use]
    pub fn tracked(
        mut self,
        handle: &PopoverHandle,
    ) -> Self {
        self.handle = Some(handle.clone());
        self
    }
}

impl RenderOnce for Popover {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let key = (self.id.clone(), "popover");
        let state = self.handle.map_or_else(
            || window.use_keyed_state(key, cx, |_, cx| State::closed(cx)),
            |handle| handle.state,
        );
        let opener = state.clone();
        let id = self.id.clone();
        let wrapper = div()
            .id(self.id)
            .relative()
            .child(self.trigger)
            .click_target()
            .on_click(move |_, window, cx| open(&opener, window, cx));
        if !state.read(cx).open {
            return wrapper.into_any_element();
        }
        let closer = state.clone();
        let content = self.content;
        let panel: popup::Content = Rc::new(move |window, cx| panel(&state, &content, window, cx));
        wrapper
            .child(popup::click_away(
                (id.clone(), "away"),
                move |window, cx| {
                    close(&closer, window, cx);
                },
            ))
            .child(popup::placed(
                (id, "panel").into(),
                self.placement,
                OFFSET,
                panel,
            ))
            .into_any_element()
    }
}

fn panel(
    state: &Entity<State>,
    content: &Content,
    window: &mut Window,
    cx: &mut App,
) -> AnyElement {
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let focus = state.read(cx).focus.clone();
    let card = div()
        .id("ui-popover")
        .track_focus(&focus)
        .occlude()
        .p(px(PADDING))
        .rounded(radius::LG)
        .border_1()
        .border_color(palette.border())
        .bg(palette.popover())
        .text_color(palette.foreground())
        .font_family(theme.ui_family())
        .shadow(shadow::lg(SHADOW_ALPHA))
        .child(content(window, cx));
    crate::Shaped::solid(card, radius::LG).into_any_element()
}

fn open(
    state: &Entity<State>,
    window: &mut Window,
    cx: &mut App,
) {
    if state.read(cx).open {
        return;
    }
    let focus = state.read(cx).focus.clone();
    state.update(cx, |state, cx| state.opened(window, cx));
    window.focus(&focus, cx);
}

fn close(
    state: &Entity<State>,
    window: &mut Window,
    cx: &mut App,
) {
    let focus = state.read(cx).focus.clone();
    let from = state.update(cx, State::closing);
    if let Some(from) = from.filter(|_| focus.contains_focused(window, cx)) {
        window.focus(&from, cx);
    }
}

opaque_debug!(Popover);

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, Visibility, point, px};

    use super::*;
    use crate::control::Button;
    use crate::testing::test_support::probe::{open, open_floating, settle};

    fn build(
        _: &mut Window,
        _: &mut App,
    ) -> Popover {
        Popover::new("pop", Button::new("trigger", "Open"), |_, _| {
            div()
                .id("popover-body")
                .debug_selector(|| "popover-body".into())
                .w(px(80.0))
                .h(px(20.0))
        })
    }

    #[gpui::test]
    fn clicking_the_trigger_shows_the_content_and_escape_hides_it(cx: &mut TestAppContext) {
        let cx = open(cx, build);
        assert!(cx.debug_bounds("popover-body").is_none());
        cx.simulate_click(point(px(10.0), px(10.0)), gpui::Modifiers::none());
        cx.run_until_parked();
        assert!(cx.debug_bounds("popover-body").is_some());
        cx.simulate_keystrokes("escape");
        assert!(cx.debug_bounds("popover-body").is_none());
    }

    fn holding(
        field: &gpui::FocusHandle,
        shown: &Rc<std::cell::Cell<Visibility>>,
    ) -> Popover {
        let (field, shown) = (field.clone(), Rc::clone(shown));
        Popover::new("pop", Button::new("trigger", "Open"), move |_, _| {
            let child = div().size(px(20.0)).track_focus(&field);
            div()
                .debug_selector(|| "popover-body".into())
                .size(px(40.0))
                .children((shown.get() == Visibility::Visible).then_some(child))
        })
    }

    #[gpui::test]
    fn escape_closes_it_after_the_element_holding_its_keyboard_is_gone(cx: &mut TestAppContext) {
        let field = cx.update(|cx| cx.focus_handle());
        let shown = Rc::new(std::cell::Cell::new(Visibility::Visible));
        let (inner, showing) = (field.clone(), Rc::clone(&shown));
        let cx = open(cx, move |_, _| holding(&inner, &showing));
        cx.simulate_click(point(px(10.0), px(10.0)), gpui::Modifiers::none());
        cx.run_until_parked();
        cx.update(|window, cx| window.focus(&field, cx));
        cx.run_until_parked();
        shown.set(Visibility::Hidden);
        cx.update(|window, _| window.refresh());
        settle(cx);
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(cx.debug_bounds("popover-body").is_none());
    }

    #[gpui::test]
    fn a_right_placement_opens_beside_the_trigger(cx: &mut TestAppContext) {
        let cx = open(cx, |window, cx| {
            build(window, cx).placement(Placement::Right)
        });
        cx.simulate_click(point(px(10.0), px(10.0)), gpui::Modifiers::none());
        cx.run_until_parked();
        let trigger = cx.debug_bounds("probe").unwrap_or_default();
        let body = cx.debug_bounds("popover-body").unwrap_or_default();
        assert!(
            body.origin.x >= trigger.right(),
            "{body:?} right of {trigger:?}"
        );
    }

    #[gpui::test]
    fn pressing_outside_closes_it(cx: &mut TestAppContext) {
        let cx = open(cx, build);
        cx.simulate_click(point(px(10.0), px(10.0)), gpui::Modifiers::none());
        cx.run_until_parked();
        cx.simulate_click(point(px(700.0), px(500.0)), gpui::Modifiers::none());
        cx.run_until_parked();
        assert!(cx.debug_bounds("popover-body").is_none());
    }

    #[gpui::test]
    fn an_open_popover_is_drawn_in_the_window_takes_the_keyboard_and_a_press_on_a_web_view_closes_it(
        cx: &mut TestAppContext
    ) {
        let mut owner = open_floating(cx, build);
        owner.simulate_click(point(px(10.0), px(10.0)), gpui::Modifiers::none());
        owner.run_until_parked();
        assert!(owner.debug_bounds("popover-body").is_some());
        assert_eq!(
            crate::testing::covered(&mut owner).1.len(),
            1,
            "its card covers"
        );
        assert!(owner.update(|window, cx| window.focused(cx).is_some()));
        owner.simulate_keystrokes("escape");
        settle(&mut owner);
        assert!(
            owner.debug_bounds("popover-body").is_none(),
            "escape closes it"
        );
        owner.simulate_click(point(px(10.0), px(10.0)), gpui::Modifiers::none());
        owner.run_until_parked();
        owner.update(crate::Cover::press_outside);
        settle(&mut owner);
        assert!(
            owner.debug_bounds("popover-body").is_none(),
            "a press outside closes it"
        );
        assert_eq!(crate::testing::covered(&mut owner).1, Vec::new());
    }
}
