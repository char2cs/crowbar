use codeview::Workspace;
use gpui::{App, Bounds, Corners, Entity, Pixels};
use stage::Page;
use stageview::{StageView, WebFrame, WebPlace};
use webview::{CardSide, KeyboardMotion, Touches};

pub(crate) fn keep_the_waiting_place(
    (stage, desk): (&Entity<StageView>, &Entity<Workspace>),
    cx: &mut App,
) {
    let desk = desk.clone();
    stage.update(cx, |stage, _| {
        stage.measure_the_waiting_page(move |room, cx| wait_at(&desk, room, cx));
    });
}

fn wait_at(
    desk: &Entity<Workspace>,
    room: Bounds<Pixels>,
    cx: &mut App,
) {
    desk.update(cx, |desk, cx| desk.wait_at(room, cx));
}

#[derive(Debug)]
pub(super) struct DeskFrame(pub(super) Entity<Workspace>, pub(super) Page);

impl WebFrame for DeskFrame {
    fn place(
        &self,
        place: WebPlace,
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, cx| {
            desk.place(self.1, Some(place), cx);
        });
    }

    fn place_with_keyboard(
        &self,
        place: WebPlace,
        motion: KeyboardMotion,
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, _| {
            desk.place_with_keyboard(self.1, place, motion);
        });
    }

    fn darken(
        &self,
        shade: f32,
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, _| desk.darken(self.1, shade));
    }

    fn lie_under_a_card(
        &self,
        side: Option<CardSide>,
        cx: &mut App,
    ) {
        self.0
            .update(cx, |desk, _| desk.lie_under_a_card(self.1, side));
    }

    fn round(
        &self,
        corners: Corners<Pixels>,
        cx: &mut App,
    ) {
        if self.1 == Page::Thread {
            self.0.update(cx, |desk, _| desk.round_the_chat(corners));
        }
    }

    fn set_touches(
        &self,
        touches: Touches,
        cx: &mut App,
    ) {
        self.0
            .update(cx, |desk, _| desk.set_touches(self.1, touches));
    }

    fn hide(
        &self,
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, cx| desk.place(self.1, None, cx));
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
