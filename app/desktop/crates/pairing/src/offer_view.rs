use std::rc::Rc;
use std::sync::Arc;

mod code_picture;
mod offer_body;
mod offer_source;
mod scan;
mod scan_body;

use gpui::{
    AnyElement, Context, Div, EventEmitter, InteractiveElement as _, IntoElement, ParentElement,
    Pixels, Render, Styled, Window, div, px,
};
use store::{DeviceOffer, Offer, OfferState};
use ui::{Button, ButtonSize, ButtonVariant, Dialog, DialogSize, Palette, Surface, Theme};

use crate::event::Event;
use crate::look::GAP;
use crate::offer_view::offer_source::OfferSource;
use crate::offer_view::scan::Scan;
use crate::offer_view::scan_body::scan_body;

const TITLE: &str = "Add a device";
const AGAIN: &str = "Show a new code";
const LAPSED_ROOM: Pixels = px(24.0);

pub struct OfferView {
    source: Rc<dyn OfferSource>,
}

impl std::fmt::Debug for OfferView {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("OfferView").finish_non_exhaustive()
    }
}

impl EventEmitter<Event> for OfferView {}

impl OfferView {
    pub fn new(offer: Arc<DeviceOffer>) -> Self {
        Self::over(Rc::new(offer))
    }

    fn over(source: Rc<dyn OfferSource>) -> Self {
        Self { source }
    }

    fn new_code(&mut self) {
        if self.source.state() != OfferState::Minting {
            self.source.renew();
        }
    }

    fn again(cx: &mut Context<'_, Self>) -> Div {
        let button = Button::new("device-offer-again", AGAIN)
            .size(ButtonSize::Sm)
            .on_click(cx.listener(|this, _, _, _| this.new_code()));
        div()
            .debug_selector(|| "device-offer-again".into())
            .flex()
            .justify_center()
            .py(LAPSED_ROOM)
            .child(button)
    }

    fn body(
        state: &OfferState,
        look: (&Palette, &'static str),
        scale: f32,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        match state {
            OfferState::Ready(offer) => Self::ready(offer, look, scale),
            OfferState::Minting => offer_body::minting(look.0).into_any_element(),
            OfferState::Failed => offer_body::failed(look.0).into_any_element(),
            OfferState::Lapsed => Self::again(cx).into_any_element(),
        }
    }

    fn ready(
        offer: &Offer,
        look: (&Palette, &'static str),
        scale: f32,
    ) -> AnyElement {
        match Scan::of(offer) {
            Some(scan) => scan_body(offer, scan, look, scale).into_any_element(),
            None => offer_body::offer_body(offer, look).into_any_element(),
        }
    }

    fn footer(
        state: &OfferState,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let mut renew = Button::new("device-offer-new-code", "New code")
            .variant(ButtonVariant::Ghost)
            .size(ButtonSize::Sm)
            .on_click(cx.listener(|this, _, _, _| this.new_code()));
        if *state == OfferState::Minting {
            renew = renew.disabled();
        }
        let done = Button::new("device-offer-done", "Done")
            .size(ButtonSize::Sm)
            .on_click(cx.listener(|this, _, _, cx| Self::close(this, cx)));
        let offered = *state != OfferState::Lapsed;
        div()
            .flex()
            .gap(GAP)
            .children(offered.then_some(renew))
            .child(done)
    }

    fn size(state: &OfferState) -> DialogSize {
        match state {
            OfferState::Ready(offer) if Scan::of(offer).is_some() => DialogSize::Base,
            _ => DialogSize::Sm,
        }
    }

    fn close(
        _: &mut Self,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(Event::Close);
    }
}

impl Render for OfferView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let state = self.source.state();
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let mono = Theme::of(window, cx).mono_family();
        let body = Self::body(&state, (&palette, mono), window.scale_factor(), cx);
        let me = cx.entity();
        Dialog::new("device-offer")
            .title(TITLE)
            .size(Self::size(&state))
            .body(div().child(body))
            .footer(Self::footer(&state, cx))
            .on_close(move |_, cx| me.update(cx, Self::close))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use gpui::{AppContext as _, Entity, TestAppContext};

    use super::*;

    struct Fake {
        state: RefCell<OfferState>,
        renewed: RefCell<usize>,
    }

    impl OfferSource for Fake {
        fn state(&self) -> OfferState {
            self.state.borrow().clone()
        }

        fn renew(&self) {
            *self.renewed.borrow_mut() += 1;
        }
    }

    fn open(
        cx: &mut TestAppContext,
        state: OfferState,
    ) -> (Rc<Fake>, Entity<OfferView>) {
        let fake = Rc::new(Fake {
            state: RefCell::new(state),
            renewed: RefCell::new(0),
        });
        let source: Rc<dyn OfferSource> = Rc::clone(&fake) as _;
        let view = cx.new(|_| OfferView::over(source));
        (fake, view)
    }

    #[gpui::test]
    fn a_new_code_is_asked_for_only_once_the_last_one_settled(cx: &mut TestAppContext) {
        let (fake, view) = open(cx, OfferState::Minting);
        view.update(cx, |this, _| this.new_code());
        *fake.state.borrow_mut() = OfferState::Failed;
        view.update(cx, |this, _| this.new_code());
        assert_eq!(*fake.renewed.borrow(), 1);
    }

    #[gpui::test]
    fn done_closes_the_dialog(cx: &mut TestAppContext) {
        let (_, view) = open(cx, OfferState::Failed);
        let closed = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&closed);
        let record = move |_, event: &Event, _: &mut gpui::App| sink.borrow_mut().push(*event);
        cx.update(|cx| cx.subscribe(&view, record).detach());
        view.update(cx, OfferView::close);
        assert_eq!(*closed.borrow(), [Event::Close]);
    }

    fn ready(picture: Vec<String>) -> OfferState {
        OfferState::Ready(Offer {
            code: "482 913".to_owned(),
            until: "1:15 AM".to_owned(),
            addresses: vec!["192.168.1.4:3737".to_owned()],
            fingerprint: "SHA256:7c1e".to_owned(),
            link: String::new(),
            picture,
        })
    }

    fn drawn(
        cx: &mut TestAppContext,
        state: OfferState,
    ) -> (bool, bool) {
        cx.update(|cx| ui::init(cx).unwrap());
        let fake = Rc::new(Fake {
            state: RefCell::new(state),
            renewed: RefCell::new(0),
        });
        let source: Rc<dyn OfferSource> = fake;
        let (_, cx) = cx.add_window_view(|_, _| OfferView::over(source));
        (
            cx.debug_bounds("device-offer-code").is_some(),
            cx.debug_bounds("device-offer-again").is_some(),
        )
    }

    #[gpui::test]
    fn the_code_to_scan_is_shown_only_while_a_newer_daemon_s_code_runs(cx: &mut TestAppContext) {
        let cases = [
            (ready(vec!["1".repeat(21); 21]), (true, false)),
            (ready(Vec::new()), (false, false)),
            (OfferState::Lapsed, (false, true)),
        ];
        for (state, want) in cases {
            assert_eq!(drawn(cx, state.clone()), want, "{state:?}");
        }
    }

    #[gpui::test]
    fn show_a_new_code_asks_for_one(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let fake = Rc::new(Fake {
            state: RefCell::new(OfferState::Lapsed),
            renewed: RefCell::new(0),
        });
        let source: Rc<dyn OfferSource> = Rc::clone(&fake) as _;
        let (_, cx) = cx.add_window_view(|_, _| OfferView::over(source));
        let row = cx.debug_bounds("device-offer-again").unwrap();
        cx.simulate_click(row.center(), gpui::Modifiers::none());
        assert_eq!(*fake.renewed.borrow(), 1);
    }
}
