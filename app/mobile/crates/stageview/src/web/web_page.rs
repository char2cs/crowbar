use std::rc::Rc;

use gpui::{Bounds, Context, IntoElement, Pixels, Render, Styled as _, Window, canvas};
use webview::{KeyboardMotion, Placement, Touches, Visibility};

use crate::web::web_frame::WebFrame;

const OPAQUE: f32 = 1.0;
const SAME: f64 = 0.01;

pub struct WebPage {
    frame: Rc<dyn WebFrame>,
    placed: Option<Placement>,
    shade: f32,
    touches: Touches,
}

impl std::fmt::Debug for WebPage {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("WebPage")
            .field("placed", &self.placed)
            .field("shade", &self.shade)
            .finish_non_exhaustive()
    }
}

impl WebPage {
    #[must_use]
    pub fn new(frame: Rc<dyn WebFrame>) -> Self {
        Self {
            frame,
            placed: None,
            shade: 0.0,
            touches: Touches::Taken,
        }
    }

    pub(crate) fn darken(
        &mut self,
        shade: f32,
    ) {
        if self.shade.total_cmp(&shade).is_eq() {
            return;
        }
        self.shade = shade;
        said(self.frame.darken(shade));
    }

    pub(crate) fn set_touches(
        &mut self,
        touches: Touches,
    ) {
        if self.touches == touches {
            return;
        }
        self.touches = touches;
        said(self.frame.set_touches(touches));
    }

    pub(crate) fn hide(&mut self) {
        if self.placed.take().is_some() {
            said(self.frame.set_visibility(Visibility::Hidden));
        }
    }

    pub(crate) fn rise(
        &mut self,
        by: f64,
        motion: KeyboardMotion,
    ) {
        let Some(placed) = &mut self.placed else {
            return;
        };
        for bounds in [&mut placed.page, &mut placed.clip] {
            bounds.height = (bounds.height - by).max(0.0);
        }
        said(self.frame.place_with_keyboard(*placed, motion));
    }

    fn stand(
        &mut self,
        page: Bounds<Pixels>,
        seen: Bounds<Pixels>,
    ) {
        let placement = Placement {
            page: of(page),
            clip: of(page.intersect(&seen)),
            opacity: OPAQUE,
        };
        let before = self.placed;
        if before.is_some_and(|before| is_there(before, placement)) {
            return;
        }
        self.placed = Some(placement);
        said(self.frame.place(placement));
        if before.is_none() {
            said(self.frame.set_visibility(Visibility::Shown));
        }
    }
}

impl Render for WebPage {
    fn render(
        &mut self,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let page = cx.entity();
        canvas(
            move |bounds, window, cx| {
                let seen = window.content_mask().bounds;
                page.update(cx, |page, _| page.stand(bounds, seen));
            },
            |_, (), _, _| {},
        )
        .size_full()
    }
}

fn is_there(
    before: Placement,
    placement: Placement,
) -> bool {
    let edges = |placement: Placement| {
        [placement.page, placement.clip].map(|it| [it.x, it.y, it.width, it.height])
    };
    let before = edges(before).into_iter().flatten();
    let now = edges(placement).into_iter().flatten();
    before.zip(now).all(|(was, is)| (was - is).abs() < SAME)
}

fn of(bounds: Bounds<Pixels>) -> webview::Bounds {
    webview::Bounds {
        x: bounds.origin.x.into(),
        y: bounds.origin.y.into(),
        width: bounds.size.width.into(),
        height: bounds.size.height.into(),
    }
}

fn said(result: webview::Result<()>) {
    if let Err(error) = result {
        tracing::error!(%error, "the web page did not follow");
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, Entity, ParentElement as _, TestAppContext, div, px};
    use webview::Call;

    use super::*;
    use crate::test_support::web::{Web, web};

    struct Room(Entity<WebPage>);

    impl Render for Room {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let page = div().w(px(300.0)).h(px(400.0)).flex_none();
            div()
                .w(px(200.0))
                .h(px(400.0))
                .overflow_hidden()
                .child(page.child(self.0.clone()))
        }
    }

    fn heights(web: &Web) -> Vec<(f64, f64)> {
        let calls = web.mock.calls();
        let placed = calls.into_iter().filter_map(|call| match call {
            Call::Place { placement, .. } | Call::PlaceWithKeyboard { placement, .. } => {
                Some((placement.clip.width, placement.page.height))
            },
            _ => None,
        });
        placed.collect()
    }

    #[gpui::test]
    fn a_page_is_cut_where_its_room_ends_and_placed_once(cx: &mut TestAppContext) {
        let web = web();
        let page = cx.new(|_| WebPage::new(Rc::clone(&web.frame)));
        let shown = page.clone();
        let (_, cx) = cx.add_window_view(|_, _| Room(shown));
        cx.run_until_parked();
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        assert_eq!(
            heights(&web),
            [(200.0, 400.0)],
            "placed once, 200 of 300 seen"
        );
        page.update(cx, |page, _| page.hide());
        page.update(cx, |page, _| page.hide());
        let shown = web.visibilities();
        assert_eq!(shown, [Visibility::Shown, Visibility::Hidden]);
    }

    #[gpui::test]
    fn a_page_that_is_seen_makes_room_for_the_keyboard(cx: &mut TestAppContext) {
        let web = web();
        let page = cx.new(|_| WebPage::new(Rc::clone(&web.frame)));
        let motion = KeyboardMotion {
            seconds: 0.25,
            curve: 7,
        };
        page.update(cx, |page, _| page.rise(300.0, motion));
        assert_eq!(heights(&web), [], "a hidden page stays where it is");
        let shown = page.clone();
        let (_, cx) = cx.add_window_view(|_, _| Room(shown));
        cx.run_until_parked();
        page.update(cx, |page, _| page.rise(300.0, motion));
        assert_eq!(heights(&web), [(200.0, 400.0), (200.0, 100.0)]);
    }

    #[gpui::test]
    fn a_shade_is_said_once(cx: &mut TestAppContext) {
        let web = web();
        let page = cx.new(|_| WebPage::new(Rc::clone(&web.frame)));
        page.update(cx, |page, _| {
            [0.0, 0.2, 0.2, 0.0].map(|shade| page.darken(shade))
        });
        assert_eq!(web.shades(), [0.2, 0.0]);
    }

    #[gpui::test]
    fn who_gets_the_touches_is_said_once(cx: &mut TestAppContext) {
        use Touches::{LetThrough, Taken};
        let web = web();
        let page = cx.new(|_| WebPage::new(Rc::clone(&web.frame)));
        page.update(cx, |page, _| {
            [Taken, LetThrough, LetThrough, Taken].map(|touches| page.set_touches(touches))
        });
        assert_eq!(web.touches(), [LetThrough, Taken]);
    }
}
