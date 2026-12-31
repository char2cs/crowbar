use codeview::Workspace;
use gpui::{App, Bounds, Entity, Pixels};
use stage::Page;
use stageview::WebFrame;
use webview::{KeyboardMotion, Touches};

#[derive(Debug)]
pub(super) struct ThreadFrame(pub(super) Entity<Workspace>);

impl WebFrame for ThreadFrame {
    fn place(
        &self,
        place: (Bounds<Pixels>, Bounds<Pixels>),
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, cx| {
            desk.place(Page::Thread, Some(place), cx);
        });
    }

    fn place_with_keyboard(
        &self,
        place: (Bounds<Pixels>, Bounds<Pixels>),
        motion: KeyboardMotion,
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, _| {
            desk.place_with_keyboard(Page::Thread, place, motion);
        });
    }

    fn darken(
        &self,
        shade: f32,
        cx: &mut App,
    ) {
        self.0.read(cx).darken(Page::Thread, shade);
    }

    fn set_touches(
        &self,
        touches: Touches,
        cx: &mut App,
    ) {
        self.0.read(cx).set_touches(Page::Thread, touches);
    }

    fn hide(
        &self,
        cx: &mut App,
    ) {
        self.0
            .update(cx, |desk, cx| desk.place(Page::Thread, None, cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn the_web_page_leaves_with_the_page_it_stands_on(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));

        assert!(opened.web.shown().is_some());
        opened.press("back-thread");
        assert_eq!(opened.web.shown(), None);
    }
}
