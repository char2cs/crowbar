use gpui::{
    Bounds, BoxShadow, Context, Div, EventEmitter, Hsla, InteractiveElement, IntoElement,
    MouseButton, ParentElement, Pixels, Render, Size, Styled, Window, div, point, px, rgba, size,
};
use panehost::VisiblePane;
use protocol::PaneId;
use ui::{Surface, Theme};

use crate::shell::dialogs::new_thread_event::NewThreadEvent;
use crate::shell::window::pixels;

const WIDTH: f32 = 720.0;
const HEIGHT: f32 = 300.0;
const TOP: f32 = 180.0;
const RADIUS: f32 = 14.0;
const SCRIM: u32 = 0x0000_004d;
const SHADOW: u32 = 0x0000_00b3;
const SHADOW_DROP: f32 = 30.0;
const SHADOW_BLUR: f32 = 140.0;
const SHADOW_SPREAD: f32 = -15.0;
const RING: f32 = 1.0;

pub(crate) struct NewThreadModal {
    pane: PaneId,
}

impl EventEmitter<NewThreadEvent> for NewThreadModal {}

impl NewThreadModal {
    pub(crate) fn new(pane: PaneId) -> Self {
        Self { pane }
    }

    pub(crate) fn pane(&self) -> &PaneId {
        &self.pane
    }
}

pub(crate) fn card_bounds(window: Size<Pixels>) -> Bounds<Pixels> {
    let card = size(px(WIDTH), px(HEIGHT));
    let left = ((window.width - card.width) / 2.0).max(px(0.0));
    let top = px(TOP).min(window.height - card.height).max(px(0.0));
    Bounds::new(point(left, top), card)
}

pub(crate) fn visible_card(
    pane: PaneId,
    window: Size<Pixels>,
) -> VisiblePane {
    VisiblePane {
        pane,
        bounds: pixels::to_bounds(card_bounds(window)),
        corners: card_corners(),
    }
}

fn card_corners() -> webview::Corners {
    let radius = f64::from(RADIUS);
    webview::Corners {
        top_left: radius,
        top_right: radius,
        bottom_right: radius,
        bottom_left: radius,
    }
}

fn shadows(ring: Hsla) -> Vec<BoxShadow> {
    let drop = BoxShadow {
        color: rgba(SHADOW).into(),
        offset: point(px(0.0), px(SHADOW_DROP)),
        blur_radius: px(SHADOW_BLUR),
        spread_radius: px(SHADOW_SPREAD),
        inset: false,
    };
    let ring = BoxShadow {
        color: ring,
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: px(RING),
        inset: false,
    };
    vec![drop, ring]
}

fn card(
    window: Size<Pixels>,
    cx: &gpui::App,
) -> Div {
    let at = card_bounds(window);
    let palette = Theme::of(cx).palette(Surface::Window);
    div()
        .debug_selector(|| "new-thread-card".into())
        .absolute()
        .left(at.origin.x)
        .top(at.origin.y)
        .w(at.size.width)
        .h(at.size.height)
        .rounded(px(RADIUS))
        .bg(palette.background())
        .shadow(shadows(palette.border()))
        .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
}

impl Render for NewThreadModal {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let dismiss = cx.listener(|_, _, _, cx| cx.emit(NewThreadEvent::Dismiss));
        div()
            .occlude()
            .size_full()
            .bg(rgba(SCRIM))
            .on_mouse_down(MouseButton::Left, dismiss)
            .child(card(window.viewport_size(), cx))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext};

    use super::*;

    type Placed = ((f32, f32), (f32, f32, f32, f32));

    const CASES: &[Placed] = &[
        ((1280.0, 800.0), (280.0, 180.0, 720.0, 300.0)),
        ((1000.0, 400.0), (140.0, 100.0, 720.0, 300.0)),
        ((600.0, 200.0), (0.0, 0.0, 720.0, 300.0)),
    ];

    fn placed((width, height): (f32, f32)) -> (f32, f32, f32, f32) {
        let card = card_bounds(size(px(width), px(height)));
        let (origin, extent) = (card.origin, card.size);
        (
            origin.x.into(),
            origin.y.into(),
            extent.width.into(),
            extent.height.into(),
        )
    }

    #[test]
    fn the_card_is_720_by_300_at_180_from_the_top_and_stays_inside_a_short_window() {
        for &(window, expected) in CASES {
            assert_eq!(placed(window), expected, "{window:?}");
        }
    }

    #[gpui::test]
    fn a_press_on_the_scrim_asks_to_dismiss_and_one_on_the_card_does_not(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
        let pane = PaneId::new("n").unwrap();
        let (modal, cx) = cx.add_window_view(|_, _| NewThreadModal::new(pane));
        let heard = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&heard);
        let record = move |_, event: &NewThreadEvent, _: &mut gpui::App| {
            sink.borrow_mut().push(*event);
        };
        cx.update(|_, cx| cx.subscribe(&modal, record).detach());
        cx.run_until_parked();
        let card = cx.debug_bounds("new-thread-card").expect("a card");
        cx.simulate_click(card.center(), Modifiers::none());
        assert_eq!(heard.borrow().len(), 0, "the card");
        cx.simulate_click(point(px(2.0), px(2.0)), Modifiers::none());
        assert_eq!(*heard.borrow(), [NewThreadEvent::Dismiss], "the scrim");
    }
}
