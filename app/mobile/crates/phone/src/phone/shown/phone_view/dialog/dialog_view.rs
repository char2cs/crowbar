use gpui::{
    App, Context, Div, Entity, EventEmitter, InteractiveElement as _, IntoElement,
    ParentElement as _, Pixels, Render, SharedString, Stateful, StatefulInteractiveElement as _,
    Styled as _, Window, div, px,
};
use stageview::WebPage;
use ui::{
    ClickTarget as _, PartRole, ReadPart, Readable as _, Spinner, Surface, Theme, touch_wash,
};

use crate::phone::shown::phone_view::dialog::dialog_event::DialogEvent;

const CANCEL: &str = "dialog-cancel";
const TITLE: &str = "dialog-title";
const HEIGHT: f32 = 56.0;
const EDGE: f32 = 8.0;
const GAP: f32 = 10.0;
const REACH: (f32, f32) = (44.0, 12.0);
const NAME: f32 = 17.0;
const FROM: f32 = 11.5;
const SPINNER: f32 = 18.0;

#[derive(Debug)]
pub(super) struct DialogView {
    title: SharedString,
    from: SharedString,
    page: Entity<WebPage>,
    is_busy: bool,
}

impl EventEmitter<DialogEvent> for DialogView {}

impl DialogView {
    pub(super) fn new(
        (title, from): (&str, &str),
        page: Entity<WebPage>,
    ) -> Self {
        Self {
            title: title.to_owned().into(),
            from: from.to_owned().into(),
            page,
            is_busy: false,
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

    fn cancel(
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Stateful<Div> {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        div()
            .id(CANCEL)
            .debug_selector(|| CANCEL.into())
            .relative()
            .flex()
            .flex_none()
            .items_center()
            .h(px(REACH.0))
            .px(px(REACH.1))
            .rounded_full()
            .text_size(px(NAME * theme.ui_scale()))
            .click_target()
            .child(touch_wash(palette.accent(), px(REACH.0 / 2.0)))
            .child("Cancel")
            .readable(ReadPart::button(CANCEL, "Cancel"))
            .on_click(cx.listener(|_, _, _, cx| cx.emit(DialogEvent::Cancelled)))
    }

    fn heading(
        &self,
        window: &Window,
        cx: &App,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let scale = theme.ui_scale();
        let part = ReadPart::new(TITLE, self.title.clone(), PartRole::Heading);
        let from = div()
            .text_size(px(FROM * scale))
            .text_color(palette.muted_foreground())
            .truncate()
            .child(self.from.clone());
        div()
            .id(TITLE)
            .flex_1()
            .min_w_0()
            .text_size(px(NAME * scale))
            .child(div().truncate().child(self.title.clone()))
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
        let safe = window.insets().safe_area;
        let busy = self
            .is_busy
            .then(|| Spinner::new("dialog-busy").size(px(SPINNER)));
        let bar = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(height(window, cx))
            .px(px(EDGE))
            .child(Self::cancel(window, cx))
            .child(self.heading(window, cx))
            .children(busy);
        div()
            .flex()
            .flex_col()
            .size_full()
            .pt(safe.top)
            .pb(safe.bottom)
            .child(bar)
            .child(div().flex_1().min_h_0().child(self.page.clone()))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::phone::shown::phone_view::dialog::test_support::{REGISTER, RESTS, WORKS, asked};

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
}
