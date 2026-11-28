use gpui::{
    Bounds, BoxShadow, Context, Div, EventEmitter, FocusHandle, Hsla, InteractiveElement,
    IntoElement, MouseButton, ParentElement, Pixels, Render, Size, Styled, Window, div, point, px,
    rgba, size,
};
use panehost::VisiblePane;
use protocol::PaneId;
use store::DraftThread;
use ui::{Surface, Theme};

use crate::shell::dialogs::new_thread_event::NewThreadEvent;
use crate::shell::window::pixels;

const WIDTH: f32 = 720.0;
const COMPOSER_HEIGHT: f32 = 300.0;
const TERMINAL_HEIGHT: f32 = 480.0;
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
    thread: String,
    back: Option<FocusHandle>,
}

impl EventEmitter<NewThreadEvent> for NewThreadModal {}

impl NewThreadModal {
    pub(crate) fn new(
        pane: PaneId,
        thread: &str,
    ) -> Self {
        Self {
            pane,
            thread: thread.to_owned(),
            back: None,
        }
    }

    pub(crate) fn returning_to(
        mut self,
        back: Option<FocusHandle>,
    ) -> Self {
        self.back = back;
        self
    }

    pub(crate) fn back(&self) -> Option<&FocusHandle> {
        self.back.as_ref()
    }

    pub(crate) fn pane(&self) -> &PaneId {
        &self.pane
    }

    pub(crate) fn visible_card(
        &self,
        window: Size<Pixels>,
    ) -> VisiblePane {
        VisiblePane {
            pane: self.pane.clone(),
            bounds: pixels::to_bounds(card_bounds(window, &self.thread)),
            corners: card_corners(),
        }
    }
}

pub(crate) fn card_bounds(
    window: Size<Pixels>,
    thread: &str,
) -> Bounds<Pixels> {
    let card = size(px(WIDTH), px(card_height(thread)));
    let left = ((window.width - card.width) / 2.0).max(px(0.0));
    let top = px(TOP).min(window.height - card.height).max(px(0.0));
    Bounds::new(point(left, top), card)
}

fn card_height(thread: &str) -> f32 {
    if DraftThread::is_draft(thread) {
        return COMPOSER_HEIGHT;
    }
    TERMINAL_HEIGHT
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
    at: Bounds<Pixels>,
    cx: &gpui::App,
) -> Div {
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
        let at = card_bounds(window.viewport_size(), &self.thread);
        div()
            .occlude()
            .size_full()
            .bg(rgba(SCRIM))
            .on_mouse_down(MouseButton::Left, dismiss)
            .child(card(at, cx))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext};

    use super::*;

    type Placed = (&'static str, (f32, f32), (f32, f32, f32, f32));

    const CASES: &[Placed] = &[
        ("draft-1", (1280.0, 800.0), (280.0, 180.0, 720.0, 300.0)),
        ("draft-1", (1000.0, 400.0), (140.0, 100.0, 720.0, 300.0)),
        ("draft-1", (600.0, 200.0), (0.0, 0.0, 720.0, 300.0)),
        ("c9", (1280.0, 800.0), (280.0, 180.0, 720.0, 480.0)),
        ("c9", (1000.0, 600.0), (140.0, 120.0, 720.0, 480.0)),
    ];

    fn placed(
        thread: &str,
        (width, height): (f32, f32),
    ) -> (f32, f32, f32, f32) {
        let card = card_bounds(size(px(width), px(height)), thread);
        let (origin, extent) = (card.origin, card.size);
        (
            origin.x.into(),
            origin.y.into(),
            extent.width.into(),
            extent.height.into(),
        )
    }

    #[test]
    fn the_card_is_taller_for_a_terminal_and_stays_inside_a_short_window() {
        for &(thread, window, expected) in CASES {
            assert_eq!(placed(thread, window), expected, "{thread} {window:?}");
        }
    }

    #[gpui::test]
    fn a_press_on_the_scrim_asks_to_dismiss_and_one_on_the_card_does_not(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
        let pane = PaneId::new("n").unwrap();
        let (modal, cx) = cx.add_window_view(|_, _| NewThreadModal::new(pane, "draft-1"));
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
