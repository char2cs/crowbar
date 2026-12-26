use gpui::{
    Bounds, BoxShadow, Context, Div, EventEmitter, FocusHandle, Hsla, InteractiveElement,
    IntoElement, MouseButton, ParentElement, Pixels, Render, Size, Styled, Window, div, point, px,
    rgba, size,
};
use panehost::VisiblePane;
use protocol::PaneId;
use store::DraftThread;
use ui::{Surface, Theme};

use crate::shell::dialogs::creation::new_thread_event::NewThreadEvent;
use crate::shell::window::frame::pixels;

const WIDTH: f32 = 720.0;
const COMPOSER_HEIGHT: f32 = 300.0;
const TERMINAL_HEIGHT: f32 = 480.0;
const TOP: f32 = 180.0;
const SIDE_ROOM: f32 = 24.0;
const BOTTOM_ROOM: f32 = 48.0;
const RADIUS: f32 = 14.0;
const SCRIM: u32 = 0x0000_004d;
const SHADOW: u32 = 0x0000_00b3;
const SHADOW_DROP: f32 = 30.0;
const SHADOW_BLUR: f32 = 140.0;
const SHADOW_SPREAD: f32 = -15.0;

pub(crate) struct NewThreadModal {
    pane: PaneId,
    thread: String,
    back: Option<FocusHandle>,
    wanted: u16,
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
            wanted: 0,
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

    pub(crate) fn fit(
        &mut self,
        wanted: u32,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let wanted = u16::try_from(wanted).unwrap_or(u16::MAX);
        let changed = std::mem::replace(&mut self.wanted, wanted) != wanted;
        if changed {
            cx.notify();
        }
        changed
    }

    pub(crate) fn visible_card(
        &self,
        window: Size<Pixels>,
    ) -> VisiblePane {
        let bounds = pixels::to_bounds(card_bounds(window, &self.thread, self.wanted));
        VisiblePane::whole(self.pane.clone(), bounds, card_corners())
    }
}

pub(crate) fn card_bounds(
    window: Size<Pixels>,
    thread: &str,
    wanted: u16,
) -> Bounds<Pixels> {
    let room = window.width - px(SIDE_ROOM * 2.0);
    let width = px(WIDTH).min(room).max(px(0.0));
    let left = (window.width - width) / 2.0;
    let (top, height) = card_extent(window.height, thread, wanted);
    Bounds::new(point(left, top), size(width, height))
}

fn card_extent(
    window: Pixels,
    thread: &str,
    wanted: u16,
) -> (Pixels, Pixels) {
    let top_for = |room: Pixels| px(TOP).min(room).max(px(0.0));
    if !DraftThread::is_draft(thread) {
        let height = px(TERMINAL_HEIGHT);
        return (top_for(window - height), height);
    }
    let least = px(COMPOSER_HEIGHT);
    let top = top_for(window - least - px(BOTTOM_ROOM));
    let most = (window - top - px(BOTTOM_ROOM)).max(least);
    (top, px(f32::from(wanted)).max(least).min(most))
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
        spread_radius: ui::stroke::HAIRLINE,
        inset: false,
    };
    vec![drop, ring]
}

fn card(
    at: Bounds<Pixels>,
    window: &Window,
    cx: &gpui::App,
) -> Div {
    let palette = Theme::of(window, cx).palette(Surface::Window);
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
        let at = card_bounds(window.viewport_size(), &self.thread, self.wanted);
        div()
            .occlude()
            .size_full()
            .bg(rgba(SCRIM))
            .on_mouse_down(MouseButton::Left, dismiss)
            .child(card(at, window, cx))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext};

    use super::*;

    type Placed = (&'static str, (f32, f32), u16, (f32, f32, f32, f32));

    const CASES: &[Placed] = &[
        ("draft-1", (1280.0, 800.0), 0, (280.0, 180.0, 720.0, 300.0)),
        (
            "draft-1",
            (1280.0, 800.0),
            420,
            (280.0, 180.0, 720.0, 420.0),
        ),
        (
            "draft-1",
            (1280.0, 800.0),
            900,
            (280.0, 180.0, 720.0, 572.0),
        ),
        (
            "draft-1",
            (1000.0, 500.0),
            900,
            (140.0, 152.0, 720.0, 300.0),
        ),
        ("draft-1", (640.0, 480.0), 900, (24.0, 132.0, 592.0, 300.0)),
        ("draft-1", (600.0, 200.0), 0, (24.0, 0.0, 552.0, 300.0)),
        ("c9", (1280.0, 800.0), 900, (280.0, 180.0, 720.0, 480.0)),
        ("c9", (1000.0, 600.0), 0, (140.0, 120.0, 720.0, 480.0)),
    ];

    fn placed(
        thread: &str,
        (width, height): (f32, f32),
        wanted: u16,
    ) -> (f32, f32, f32, f32) {
        let card = card_bounds(size(px(width), px(height)), thread, wanted);
        let (origin, extent) = (card.origin, card.size);
        (
            origin.x.into(),
            origin.y.into(),
            extent.width.into(),
            extent.height.into(),
        )
    }

    #[test]
    fn the_card_grows_with_its_text_and_stops_short_of_the_window_s_bottom() {
        for &(thread, window, wanted, expected) in CASES {
            let at = placed(thread, window, wanted);
            assert_eq!(at, expected, "{thread} {window:?} {wanted}");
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
