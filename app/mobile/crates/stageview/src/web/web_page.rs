use std::rc::Rc;

use gpui::{
    Bounds, Context, Corners, IntoElement, Pixels, Render, Styled as _, Window, canvas, px, size,
};
use webview::{KeyboardMotion, Touches};

use crate::web::web_frame::WebFrame;
use crate::web::web_place::WebPlace;

const SAME: Pixels = px(0.01);

pub struct WebPage {
    frame: Rc<dyn WebFrame>,
    placed: Option<WebPlace>,
    covered: Pixels,
    shade: Option<f32>,
    touches: Option<Touches>,
    corners: Corners<Pixels>,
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
            covered: Pixels::ZERO,
            shade: None,
            touches: None,
            corners: Corners::default(),
        }
    }

    pub(crate) fn darken(
        &mut self,
        shade: f32,
        cx: &mut Context<'_, Self>,
    ) {
        let is_told = self
            .shade
            .is_some_and(|told| told.total_cmp(&shade).is_eq());
        if is_told {
            return;
        }
        self.shade = Some(shade);
        self.frame.darken(shade, cx);
    }

    pub(crate) fn set_touches(
        &mut self,
        touches: Touches,
        cx: &mut Context<'_, Self>,
    ) {
        if self.touches == Some(touches) {
            return;
        }
        self.touches = Some(touches);
        self.frame.set_touches(touches, cx);
    }

    pub(crate) fn round(
        &mut self,
        page: Corners<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let below = Corners {
            top_left: Pixels::ZERO,
            top_right: Pixels::ZERO,
            ..page
        };
        if self.corners != below {
            self.corners = below;
            self.frame.round(below, cx);
        }
    }

    pub(crate) fn hide(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.placed.take().is_some() {
            self.frame.hide(cx);
        }
    }

    pub fn cover(
        &mut self,
        covered: Pixels,
    ) {
        self.covered = covered;
    }

    pub fn rise(
        &mut self,
        covered: Pixels,
        motion: KeyboardMotion,
        cx: &mut Context<'_, Self>,
    ) {
        self.covered = covered;
        let Some(was) = self.placed else {
            return;
        };
        let by = covered - was.covered;
        let place = WebPlace {
            page: shortened(was.page, by),
            seen: shortened(was.seen, by),
            covered,
        };
        self.placed = Some(place);
        self.frame.place_with_keyboard(place, motion, cx);
    }

    fn stand(
        &mut self,
        page: Bounds<Pixels>,
        seen: Bounds<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let place = WebPlace {
            page,
            seen: page.intersect(&seen),
            covered: self.covered,
        };
        if self.placed.is_some_and(|was| is_same(was, place)) {
            return;
        }
        self.placed = Some(place);
        self.frame.place(place, cx);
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
                page.update(cx, |page, cx| page.stand(bounds, seen, cx));
            },
            |_, (), _, _| {},
        )
        .size_full()
    }
}

fn shortened(
    bounds: Bounds<Pixels>,
    by: Pixels,
) -> Bounds<Pixels> {
    let height = (bounds.size.height - by).max(Pixels::ZERO);
    Bounds::new(bounds.origin, size(bounds.size.width, height))
}

fn is_same(
    was: WebPlace,
    is: WebPlace,
) -> bool {
    let edges = |bounds: Bounds<Pixels>| {
        let (origin, size) = (bounds.origin, bounds.size);
        [origin.x, origin.y, size.width, size.height]
    };
    let all = |place: WebPlace| {
        let edges = edges(place.page).into_iter().chain(edges(place.seen));
        edges.chain([place.covered])
    };
    let mut both = all(was).zip(all(is));
    both.all(|(was, is)| (was - is).abs() < SAME)
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, Entity, ParentElement as _, TestAppContext, div, px};

    use super::*;
    use crate::test_support::said::Said;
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

    fn page(
        web: &Rc<Web>,
        cx: &mut TestAppContext,
    ) -> Entity<WebPage> {
        let frame = Rc::clone(web);
        cx.new(|_| WebPage::new(frame))
    }

    fn sizes(web: &Web) -> Vec<(f32, f32)> {
        let places = web.places().into_iter();
        let size = |place: WebPlace| {
            let (page, seen) = (place.page.size, place.seen.size);
            (seen.width.into(), page.height.into())
        };
        places.map(size).collect()
    }

    #[gpui::test]
    fn a_page_is_cut_where_its_room_ends_and_placed_once(cx: &mut TestAppContext) {
        let web = web();
        let page = page(&web, cx);
        let shown = page.clone();
        let (_, cx) = cx.add_window_view(|_, _| Room(shown));
        cx.run_until_parked();
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        assert_eq!(
            sizes(&web),
            [(200.0, 400.0)],
            "placed once, 200 of 300 seen"
        );
        page.update(cx, WebPage::hide);
        page.update(cx, WebPage::hide);
        assert_eq!(web.said()[1..], [Said::Hide]);
    }

    #[gpui::test]
    fn a_page_that_is_seen_makes_room_for_the_keyboard(cx: &mut TestAppContext) {
        let web = web();
        let page = page(&web, cx);
        let motion = KeyboardMotion {
            seconds: 0.25,
            curve: 7,
        };
        page.update(cx, |page, cx| page.rise(px(300.0), motion, cx));
        assert_eq!(sizes(&web), [], "a hidden page stays where it is");
        page.update(cx, |page, _| page.cover(Pixels::ZERO));
        let shown = page.clone();
        let (_, cx) = cx.add_window_view(|_, _| Room(shown));
        cx.run_until_parked();
        page.update(cx, |page, cx| page.rise(px(300.0), motion, cx));
        assert_eq!(sizes(&web), [(200.0, 400.0), (200.0, 100.0)]);
        let covered = web.places().last().map(|place| place.covered);
        assert_eq!(covered, Some(px(300.0)), "and says how much is covered");
    }

    #[gpui::test]
    fn a_shade_is_said_once(cx: &mut TestAppContext) {
        let web = web();
        let page = page(&web, cx);
        page.update(cx, |page, cx| {
            [0.0, 0.2, 0.2, 0.0].map(|shade| page.darken(shade, cx))
        });
        assert_eq!(web.shades(), [0.0, 0.2, 0.0]);
    }

    #[gpui::test]
    fn who_gets_the_touches_is_said_once(cx: &mut TestAppContext) {
        use Touches::{LetThrough, Taken};
        let web = web();
        let page = page(&web, cx);
        page.update(cx, |page, cx| {
            [Taken, LetThrough, LetThrough, Taken].map(|touches| page.set_touches(touches, cx))
        });
        assert_eq!(web.touches(), [Taken, LetThrough, Taken]);
    }
}
