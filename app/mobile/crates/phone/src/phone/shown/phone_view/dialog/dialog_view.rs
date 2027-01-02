use gpui::{
    App, Context, Div, Entity, EventEmitter, InteractiveElement as _, IntoElement,
    ParentElement as _, Pixels, Render, SharedString, Stateful, StatefulInteractiveElement as _,
    Styled as _, Window, div, px, relative,
};
use sheet::{Face, Frame, GlassButton};
use stageview::{Foot, SafeArea, WebPage};
use ui::{
    ClickTarget as _, FittedText, IconName, PartRole, ReadPart, Readable as _, Spinner, Surface,
    Theme, touch_wash,
};

use webview::KeyboardMotion;

use crate::phone::shown::phone_view::dialog::dialog_event::DialogEvent;

const CANCEL: (&str, &str) = ("dialog-cancel", "Cancel");
const SPOT: &str = "dialog";
const APPROVAL: (&str, &str, DialogEvent) = (
    "dialog-approval",
    "Open Settings",
    DialogEvent::OpensSettings,
);
const TITLE: &str = "dialog-title";
const HEIGHT: f32 = 56.0;
const EDGE: f32 = 12.0;
const GAP: f32 = 10.0;
const REACH: (f32, f32) = (44.0, 12.0);
const NAME: f32 = 17.0;
const FROM: f32 = 11.5;
const LINE: f32 = 1.3;
const SPINNER: f32 = 18.0;
const WIDEST_BUTTON: f32 = 0.6;

pub(super) struct DialogView {
    safe_area: SafeArea,
    title: SharedString,
    from: SharedString,
    page: Entity<WebPage>,
    is_busy: bool,
    lacks_approval: bool,
    keyboard: Pixels,
}

ui::opaque_debug!(DialogView);

impl EventEmitter<DialogEvent> for DialogView {}

impl DialogView {
    pub(super) fn new(
        (title, from): (&str, &str),
        page: Entity<WebPage>,
        safe_area: SafeArea,
    ) -> Self {
        Self {
            safe_area,
            title: title.to_owned().into(),
            from: from.to_owned().into(),
            page,
            is_busy: false,
            lacks_approval: false,
            keyboard: Pixels::ZERO,
        }
    }

    pub(super) fn is_busy(&self) -> bool {
        self.is_busy
    }

    pub(super) fn name(
        &mut self,
        title: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.title = title.to_owned().into();
        cx.notify();
    }

    pub(super) fn start_work(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.is_busy = true;
        cx.notify();
    }

    pub(super) fn finish_work(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.is_busy = false;
        cx.notify();
    }

    pub(super) fn needs_approval(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.lacks_approval = true;
        cx.notify();
    }

    pub(super) fn make_room(
        &mut self,
        (height, motion): (Pixels, KeyboardMotion),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.keyboard = height;
        let below = (self.safe_area)(window).bottom;
        let covered = Foot::AboveTheEdge.covered(height, below);
        self.page
            .update(cx, |page, cx| page.rise(covered, motion, cx));
        cx.notify();
    }

    pub(super) fn cancel(
        &self,
        window: &Window,
        cx: &App,
    ) -> GlassButton {
        let safe = (self.safe_area)(window);
        let top = safe.top + (height(window, cx) - px(REACH.0)) / 2.0;
        GlassButton {
            spot: SPOT.to_owned(),
            frame: Frame::square((f32::from(safe.left) + EDGE, top.into()), REACH.0),
            face: Face::new(CANCEL, IconName::X),
        }
    }

    fn button(
        button: (&'static str, &'static str, DialogEvent),
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Stateful<Div> {
        let (id, name, event) = button;
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Ground);
        div()
            .id(id)
            .debug_selector(move || id.into())
            .relative()
            .flex()
            .min_w_0()
            .max_w(relative(WIDEST_BUTTON))
            .items_center()
            .min_h(px(REACH.0))
            .px(px(REACH.1))
            .rounded_full()
            .text_size(px(NAME * theme.ui_scale()))
            .click_target()
            .child(touch_wash(palette.accent(), px(REACH.0 / 2.0)))
            .child(div().min_w_0().truncate().child(name))
            .readable(ReadPart::button(id, name))
            .on_click(cx.listener(move |_, _, _, cx| cx.emit(event)))
    }

    fn heading(
        &self,
        window: &Window,
        cx: &App,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Ground);
        let scale = theme.ui_scale();
        let part = ReadPart::new(TITLE, self.title.clone(), PartRole::Heading);
        let height = f32::from(height(window, cx));
        let line = |text: &SharedString, size: f32| {
            let share = height * size / (NAME + FROM);
            FittedText::line(text.clone(), (size, size * LINE), (share, scale))
        };
        let from = line(&self.from, FROM).text_color(palette.muted_foreground());
        div()
            .id(TITLE)
            .flex_1()
            .min_w_0()
            .child(line(&self.title, NAME))
            .child(from)
            .readable(part.valued(Some(self.from.clone())))
    }
}

fn height(
    window: &Window,
    cx: &App,
) -> Pixels {
    px(HEIGHT * Theme::of(window, cx).ui_scale().max(1.0))
}

impl Render for DialogView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let safe = (self.safe_area)(window);
        let page = Theme::of(window, cx).palette(Surface::Ground);
        let covered = Foot::AboveTheEdge.covered(self.keyboard, safe.bottom);
        self.page.update(cx, |page, _| page.cover(covered));
        let busy = self
            .is_busy
            .then(|| Spinner::new("dialog-busy").size(px(SPINNER)));
        let approval = self
            .lacks_approval
            .then(|| Self::button(APPROVAL, window, cx));
        let (id, name) = CANCEL;
        let room = div()
            .relative()
            .flex_none()
            .size(px(REACH.0))
            .readable(ReadPart::button(id, name));
        let bar = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(height(window, cx))
            .px(px(EDGE))
            .child(room)
            .child(self.heading(window, cx))
            .children(approval)
            .children(busy);
        div()
            .flex()
            .flex_col()
            .size_full()
            .bg(page.pane_chrome_bg())
            .pt(safe.top)
            .pl(safe.left)
            .pr(safe.right)
            .pb(safe.bottom.max(self.keyboard))
            .child(bar)
            .child(div().flex_1().min_h_0().child(self.page.clone()))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use protocol::{DisplayText, ErrorCode, RequestId, RpcError};
    use store::Outcome;
    use ui::{Readout, Theme};

    use super::TITLE;
    use crate::phone::shown::phone_view::dialog::test_support::{REGISTER, RESTS, WORKS, asked};
    use crate::phone::shown::phone_view::panels::test_support::pages;

    #[gpui::test]
    fn a_page_gives_its_dialog_another_name(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        opened.web.say(REGISTER);
        opened
            .web
            .say(r#"{"sdk":1,"kind":"modal.setTitle","title":"Two files"}"#);
        opened.settle();
        let title = opened.read_part("dialog-title");
        let from = title.value.as_deref();
        assert_eq!((&*title.label, from), ("Two files", Some("Git · Studio")));
    }

    #[gpui::test]
    fn a_dialog_rests_once_its_page_is_there_and_does_nothing(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        opened.frame();
        let mut rested = opened.rested();
        for (frame, comes_to_rest) in [(REGISTER, true), (WORKS, false), (RESTS, true)] {
            opened.web.say(frame);
            opened.settle();
            opened.frame();
            assert_eq!(opened.rested() > rested, comes_to_rest, "{frame}");
            rested = opened.rested();
        }
    }

    #[gpui::test]
    fn a_page_that_lacks_approval_offers_the_settings(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        opened.web.say(REGISTER);
        let pane = opened.desk_dialog().expect("a page");
        let reason = DisplayText::new("Approve this first.").unwrap();
        opened.send(Outcome::PageAnswered {
            pane: pane.to_string(),
            request: RequestId::new(1),
            result: Err(RpcError::new(ErrorCode::NeedsApproval, reason)),
        });
        opened.press_part("dialog-approval");
        assert!(opened.find_part("dialog-approval").is_none());
        let shown = pages(&opened);
        assert_eq!(shown.last().map(String::as_str), Some("extension-git"));
    }

    #[gpui::test]
    fn the_offer_of_the_settings_grows_and_stays_on_the_screen(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        opened.web.say(REGISTER);
        let pane = opened.desk_dialog().expect("a page");
        let reason = DisplayText::new("Approve this first.").unwrap();
        opened.send(Outcome::PageAnswered {
            pane: pane.to_string(),
            request: RequestId::new(1),
            result: Err(RpcError::new(ErrorCode::NeedsApproval, reason)),
        });
        for (scale, height) in [(1.0, 44.0), (3.0, 82.0)] {
            opened
                .window
                .update(|_, cx| Theme::app(cx).with_text_scale(scale).install(cx));
            opened.settle();
            let offer = opened.window.debug_bounds("dialog-approval").expect("it");
            let tall = f32::from(offer.size.height);
            assert!((tall - height).abs() < 1.0, "at {scale}: {offer:?}");
            assert!(offer.right() <= px(402.0), "at {scale}: {offer:?}");
        }
    }

    #[gpui::test]
    fn the_heading_is_fitted_into_the_bar_at_every_accessibility_size(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        let parts = opened.window.update(Readout::of);
        let title = parts.iter().find(|part| part.id == TITLE);
        let title = title.expect("the title").label.to_string();
        let fitted: &'static str = Box::leak(format!("fitted {title}").into_boxed_str());
        for size in [28.0, 33.0, 40.0, 47.0, 53.0] {
            opened
                .window
                .update(|_, cx| Theme::app(cx).with_text_scale(size / 17.0).install(cx));
            opened.settle();
            let title = opened.window.debug_bounds(fitted).expect("the title");
            let high = f32::from(title.size.height) * 17.0 / size;
            assert!(high <= 56.0, "{size}: {title:?}");
        }
    }
}
