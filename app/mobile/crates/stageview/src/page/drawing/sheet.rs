use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, BoxShadow, Context, Corners, Div, InteractiveElement as _, IntoElement as _,
    ParentElement as _, Pixels, Point, StatefulInteractiveElement as _, Styled as _, Window, div,
    px,
};
use stage::{Page, Scene, Sides};
use ui::Theme;
use webview::Touches;

use crate::glass::header_place::HeaderPlace;
use crate::page::body::Body;
use crate::page::drawing::bar::middle_of_the_bar;
use crate::page::drawing::ground::surface_of;
use crate::page::part::part;
use crate::page::standing::Standing;
use crate::stage_view::StageView;
use crate::stage_view::draw::seen::Seen;

const WAY_TO_CODE: &str = "way-to-code";
const SHADOW: f32 = 0.18;
const SPREAD: f32 = 20.0;

impl StageView {
    pub(crate) fn sheet(
        &mut self,
        (seen, scene): (Seen, &Scene),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let id = part("page", seen.page);
        let palette = Theme::of(window, cx).palette(surface_of(seen.page));
        let corners = corners_of(seen.round);
        let ground = self.filled(seen.page, cx).ground.clone();
        let ground = ground.inspect(|ground| {
            ground.update(cx, |ground, cx| ground.round(corners, cx));
        });
        let page = div()
            .debug_selector(move || id.to_string())
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(seen.x - seen.from))
            .w(px(seen.width))
            .child(
                over()
                    .left(px(-seen.reach()))
                    .children(ground)
                    .child(round(over(), corners).bg(palette.pane_chrome_bg())),
            )
            .child(self.contents((seen, scene), window, cx))
            .when(seen.line > 0.0, |page| {
                page.child(over().right_auto().w(px(seen.line)).bg(palette.border()))
            })
            .when(seen.shade > 0.0, |page| {
                page.child(round(over(), corners).bg(gpui::black().opacity(seen.shade)))
            })
            .children(self.way_to_code(seen.page, cx));
        div()
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(seen.from))
            .w(px(seen.to - seen.from))
            .overflow_hidden()
            .child(page)
    }

    pub(crate) fn shadow(seen: &Seen) -> Option<Div> {
        let shadow = BoxShadow {
            color: gpui::black().opacity(SHADOW),
            offset: Point::default(),
            blur_radius: px(SPREAD),
            spread_radius: Pixels::ZERO,
            inset: false,
        };
        let card = over().left(px(seen.x)).right_auto().w(px(seen.width));
        let card = round(card, corners_of(seen.round)).shadow(vec![shadow]);
        seen.is_card().then_some(card)
    }

    fn contents(
        &mut self,
        (seen, scene): (Seen, &Scene),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let filling = self.filled(seen.page, cx).filling.clone();
        let web = filling.body.web().filter(|_| !self.is_covered());
        let edge = self.safe_area(window).bottom;
        if let Some(page) = web {
            let covered = filling.foot.covered(self.keyboard(), edge);
            page.update(cx, |page, _| page.cover(covered));
            let touches = self.touches_of(seen.page);
            page.update(cx, |page, cx| page.darken(seen.shade, cx));
            page.update(cx, |page, cx| page.set_touches(touches, cx));
            page.update(cx, |page, cx| page.lie_under_a_card(seen.under, cx));
            let (left, right) = seen.round;
            let left = (left - seen.sides.left).max(0.0);
            let right = (right - seen.sides.right).max(0.0);
            let below = corners_of((left, right));
            page.update(cx, |page, cx| page.round(below, cx));
        }
        let body = match filling.body {
            Body::Empty => None,
            Body::Web(_) | Body::Around(..) if self.is_covered() => None,
            Body::View(view) | Body::Around(view, _) => Some(view.into_any_element()),
            Body::Web(page) => Some(page.into_any_element()),
            Body::Levels(levels) => {
                let standing = self.standing((seen, scene), window, cx);
                return div().size_full().child(levels.stand(standing, cx));
            },
        };
        let bar = self.bar((seen, filling.header.as_ref()), window, cx);
        div()
            .relative()
            .flex()
            .flex_col()
            .size_full()
            .pt(self.top(window))
            .pb(filling.foot.room(self.keyboard(), edge))
            .children(bar)
            .child(div().relative().flex_1().min_h_0().child(cut(seen, body)))
    }

    fn standing(
        &self,
        (seen, scene): (Seen, &Scene),
        window: &Window,
        cx: &App,
    ) -> Standing {
        let place = HeaderPlace {
            column: None,
            left: 0.0,
            right: seen.width,
            middle: f32::from(self.top(window)) + middle_of_the_bar(window, cx),
            sides: seen.sides,
        };
        Standing {
            leading: place.leading_frame(),
            words: self.share_of_the_words(seen.page, window, cx),
            level: self.stage().level(),
            levels: scene.levels.clone(),
            x: seen.x,
            share_of_the_thread: self.stage().share_of_the_thread(self.moment(window, cx)),
            top: self.top(window),
            bottom: self.safe_area(window).bottom,
            sides: seen.sides,
        }
    }

    fn touches_of(
        &self,
        page: Page,
    ) -> Touches {
        if self.stage().shows_strip() || self.is_open_beneath(page) {
            return Touches::LetThrough;
        }
        Touches::Taken
    }

    pub(crate) fn is_open_beneath(
        &self,
        page: Page,
    ) -> bool {
        page == Page::Code
            && self.stage().opened() == Page::Files
            && self.stage().shows_back(Page::Files)
    }

    fn way_to_code(
        &self,
        page: Page,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let open = cx.listener(|this, _, window, cx| this.open(Page::Code, window, cx));
        self.is_open_beneath(page).then(|| {
            over()
                .id(WAY_TO_CODE)
                .occlude()
                .on_click(open)
                .into_any_element()
        })
    }
}

fn corners_of((left, right): (f32, f32)) -> Corners<Pixels> {
    Corners {
        top_left: px(left),
        top_right: px(right),
        bottom_right: px(right),
        bottom_left: px(left),
    }
}

fn round(
    sheet: Div,
    corners: Corners<Pixels>,
) -> Div {
    let left = sheet
        .rounded_tl(corners.top_left)
        .rounded_bl(corners.bottom_left);
    left.rounded_tr(corners.top_right)
        .rounded_br(corners.bottom_right)
}

fn cut(
    seen: Seen,
    body: Option<AnyElement>,
) -> Div {
    let (from, to) = seen.body;
    let Sides { left, right } = seen.sides;
    let whole = div()
        .absolute()
        .top_0()
        .bottom_0()
        .left(px(seen.x + left - from))
        .w(px(seen.width - left - right));
    div()
        .absolute()
        .top_0()
        .bottom_0()
        .left(px(from - seen.x))
        .w(px((to - from).max(0.0)))
        .overflow_hidden()
        .child(whole.children(body))
}

fn over() -> Div {
    div().absolute().inset_0()
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{Bounds, TestAppContext};
    use stage::{Gesture, Layer};
    use ui::testing::shadow_cuts;
    use webview::CardSide;

    use super::*;
    use crate::test_support::list::List;
    use crate::test_support::opened::{Opened, between, open, open_between};
    use crate::test_support::web::{Web, web};
    use crate::web::web_place::WebPlace;

    const PHONE: f32 = 402.0;

    fn with_a_web_page(
        page: Page,
        opened: &mut Opened,
    ) -> Rc<Web> {
        let web = web();
        opened.change(|view, _, cx| view.fill(page, web.filling(cx), cx));
        web
    }

    #[gpui::test]
    fn a_web_page_slides_with_its_page_in_the_same_frame(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(PHONE)));
        let web = with_a_web_page(Page::Thread, &mut opened);
        assert_eq!(web.places(), [], "an unseen page is not placed");
        opened.change(|view, window, cx| {
            view.begin(Gesture::Deeper(Layer::Pages), window, cx);
        });
        for travelled in [-60.0, -200.0, -120.0] {
            opened.change(|view, window, cx| view.follow(travelled, window, cx));
            let left = opened.bounds("page-thread").left();
            let WebPlace { page, seen, .. } = *web.places().last().unwrap();
            assert_eq!(page.left(), left, "{travelled}");
            assert_eq!(page.size.width, px(PHONE));
            assert_eq!(seen.right(), px(PHONE));
        }
    }

    #[gpui::test]
    fn a_page_that_slides_in_is_round_and_its_web_page_below(cx: &mut TestAppContext) {
        for (width, radius) in [(PHONE, 52.0), (834.0, 0.0)] {
            let mut opened = open(cx, (Page::Threads, px(width)));
            let web = with_a_web_page(Page::Thread, &mut opened);
            let deeper = Gesture::Deeper(Layer::Pages);
            opened.change(|view, window, cx| view.begin(deeper, window, cx));
            opened.change(|view, window, cx| view.follow(-120.0, window, cx));
            let corners = web.corners().last().copied().unwrap_or_default();
            assert_eq!(corners.top_left, px(0.0), "the header is above it");
            assert_eq!(corners.bottom_left, px(radius), "{width}");
            opened.settle(|view, window, cx| view.open(Page::Thread, window, cx));
            let at_rest = web.corners().last().copied().unwrap_or_default();
            assert_eq!(at_rest, Corners::default());
        }
    }

    #[gpui::test]
    fn a_body_stands_between_the_sides_and_its_ground_goes_to_the_edges(cx: &mut TestAppContext) {
        const DUO: (f32, f32, f32) = (466.0, 0.0, 84.0);
        const SIDEWAYS: (f32, f32, f32) = (874.0, 59.0, 59.0);
        type Case = ((f32, f32, f32), Page, [f32; 2], [f32; 2]);
        const CASES: [Case; 5] = [
            (DUO, Page::Thread, [0.0, 466.0], [0.0, 382.0]),
            (DUO, Page::Files, [50.0, 466.0], [50.0, 382.0]),
            (SIDEWAYS, Page::Thread, [419.0, 874.0], [419.0, 815.0]),
            (SIDEWAYS, Page::Code, [0.0, 874.0], [59.0, 815.0]),
            (SIDEWAYS, Page::Files, [479.0, 874.0], [479.0, 815.0]),
        ];
        for ((width, left, right), page, ground, body) in CASES {
            let mut opened = open_between(cx, (page, px(width)), between(left, right));
            let web = with_a_web_page(page, &mut opened);
            opened.change(|_, _, cx| cx.notify());
            let ends = |of: Bounds<Pixels>| [of.left(), of.right()].map(f32::from);
            let sheet = match page {
                Page::Thread => "page-thread",
                Page::Code => "page-code",
                _ => "page-files",
            };
            assert_eq!(ends(opened.bounds(sheet)), ground, "{page:?} on {width}");
            let placed = web.places().last().unwrap().page;
            assert_eq!(ends(placed), body, "{page:?} on {width}");
        }
    }

    #[gpui::test]
    fn a_web_page_is_round_only_where_it_reaches_the_corner(cx: &mut TestAppContext) {
        let mut opened = open_between(cx, (Page::Code, px(466.0)), between(0.0, 84.0));
        let web = with_a_web_page(Page::Code, &mut opened);
        let deeper = Gesture::Deeper(Layer::Pages);
        opened.change(|view, window, cx| view.begin(deeper, window, cx));
        opened.change(|view, window, cx| view.follow(-200.0, window, cx));
        let corners = web.corners().last().copied().unwrap_or_default();
        assert_eq!(corners, Corners::default());
    }

    #[gpui::test]
    fn a_web_page_under_another_is_cut_and_darkened(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(PHONE)));
        let web = with_a_web_page(Page::Thread, &mut opened);
        opened.change(|view, window, cx| {
            view.begin(Gesture::Deeper(Layer::Pages), window, cx);
        });
        opened.change(|view, window, cx| view.follow(-150.0, window, cx));
        let code = opened.bounds("page-code").left();
        let seen = web.places().last().unwrap().seen;
        assert_eq!(seen.right(), code);
        assert!(web.shades().last().is_some_and(|shade| *shade > 0.0));
    }

    #[gpui::test]
    fn a_web_page_is_seen_beside_the_line_of_its_column(cx: &mut TestAppContext) {
        for (width, line) in [(PHONE, 0.0), (834.0, 1.0), (1210.0, 1.0)] {
            let mut opened = open(cx, (Page::Thread, px(width)));
            let web = with_a_web_page(Page::Thread, &mut opened);
            opened.settle(|_, _, cx| cx.notify());
            let column = opened.bounds("page-thread");
            let WebPlace { page, seen, .. } = *web.places().last().unwrap();
            assert_eq!((page.left(), page.right()), (column.left(), column.right()));
            assert_eq!(seen.left(), column.left() + px(line), "{width}");
            assert_eq!(seen.right(), column.right());
        }
    }

    #[gpui::test]
    fn a_web_page_leaves_the_touches_to_what_lies_over_it(cx: &mut TestAppContext) {
        use Touches::{LetThrough, Taken};
        type Turn = fn(&mut StageView, &mut Window, &mut Context<'_, StageView>);
        const STRIP: [Turn; 2] = [
            |view, window, cx| view.open_strip(window, cx),
            |view, window, cx| view.shut_strip(window, cx),
        ];
        const FILES: [Turn; 2] = [
            |view, window, cx| view.open(Page::Files, window, cx),
            |view, window, cx| view.open(Page::Code, window, cx),
        ];
        type Case = (f32, Page, [Turn; 2]);
        const CASES: [Case; 3] = [
            (PHONE, Page::Threads, STRIP),
            (834.0, Page::Thread, STRIP),
            (PHONE, Page::Code, FILES),
        ];
        for (width, page, [lie_over, leave]) in CASES {
            let mut opened = open(cx, (page, px(width)));
            let web = with_a_web_page(page, &mut opened);
            assert_eq!(web.touches(), [Taken], "nothing lies over it");
            opened.settle(lie_over);
            opened.settle(leave);
            assert_eq!(
                web.touches(),
                [Taken, LetThrough, Taken],
                "{page:?} at {width}"
            );
        }
    }

    fn with_levels(
        cx: &mut TestAppContext,
        (width, level): (f32, u16),
    ) -> (List, Opened) {
        let mut opened = open(cx, (Page::Threads, px(width)));
        let list = opened.window.update(|_, cx| List::new(cx));
        opened.change(|view, _, cx| view.fill(Page::Threads, list.filling(), cx));
        opened.change(|view, window, cx| view.open_level(level, window, cx));
        opened.wait(Duration::from_secs(5));
        (list, opened)
    }

    #[gpui::test]
    fn the_levels_are_told_where_they_stand_in_the_same_frame(cx: &mut TestAppContext) {
        let into = Gesture::Deeper(Layer::Pages);
        let up = Gesture::Back(Layer::Path);
        let cases = [
            (PHONE, 0, (into, -100.0), 1),
            (PHONE, 1, (up, 100.0), 2),
            (834.0, 1, (up, 60.0), 2),
            (PHONE, 0, (Gesture::Strip, 40.0), 1),
        ];
        for (width, level, slide, count) in cases {
            let (list, mut opened) = with_levels(cx, (width, level));
            opened.change(|view, window, cx| view.begin(slide.0, window, cx));
            opened.change(|view, window, cx| view.follow(slide.1, window, cx));
            let scene = opened.scene();
            let page = opened.bounds("page-threads");
            let drawn = opened.window.update(|_, cx| list.drawn(cx));
            assert_eq!(drawn.levels, scene.levels, "{slide:?} at {width}");
            assert_eq!(drawn.levels.len(), count, "{slide:?} at {width}");
            let apart = drawn.x - f32::from(page.left());
            assert!(apart.abs() < 0.01, "{slide:?} at {width}: {apart}");
            assert_eq!(opened.bounds("list").size, page.size, "the whole page");
        }
    }

    fn shadows(opened: &mut Opened) -> Vec<(f32, f32)> {
        opened.window.update(|window, _| {
            let scale = window.scale_factor();
            let shadows = window.rendered_scene().shadows.iter();
            let seen = shadows.filter(|shadow| shadow.bounds.size.height.0 >= 800.0 * scale);
            let left = |from: f32| from / scale + 3.0 * SPREAD;
            seen.map(|shadow| (left(shadow.bounds.origin.x.0), shadow.color.a))
                .collect()
        })
    }

    #[gpui::test]
    fn a_card_throws_its_shadow_on_what_lies_beneath(cx: &mut TestAppContext) {
        let right = Some(CardSide::Right);
        for (width, want, told) in [
            (PHONE, vec![(PHONE - 150.0, SHADOW)], vec![right, None]),
            (834.0, Vec::new(), Vec::new()),
        ] {
            let mut opened = open(cx, (Page::Thread, px(width)));
            let web = with_a_web_page(Page::Thread, &mut opened);
            assert_eq!(shadows(&mut opened), [], "nothing lies over another");
            let deeper = Gesture::Deeper(Layer::Pages);
            opened.change(|view, window, cx| view.begin(deeper, window, cx));
            opened.change(|view, window, cx| view.follow(-150.0, window, cx));
            assert_eq!(shadows(&mut opened), want, "{width}");
            let cuts = opened.window.update(|window, _| shadow_cuts(window));
            assert!(cuts.iter().all(|cut| *cut == px(0.0)), "{width}: {cuts:?}");
            opened.settle(|view, window, cx| view.open(Page::Thread, window, cx));
            assert_eq!(shadows(&mut opened), [], "{width}");
            assert_eq!(web.cards(), told, "{width}");
        }
    }

    #[gpui::test]
    fn the_threads_beside_the_hosts_are_a_card(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(PHONE)));
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        assert_eq!(shadows(&mut opened), [(88.0, SHADOW)]);
        assert_eq!(opened.bounds("page-threads").size.width, px(PHONE));
    }

    fn quads_at(
        (x, y): (f32, f32),
        opened: &mut Opened,
    ) -> Vec<gpui::Quad> {
        opened.window.update(|window, _| {
            let scale = window.scale_factor();
            let at = gpui::point(px(x), px(y)).scale(scale);
            let quads = window.rendered_scene().quads.iter();
            let seen = |quad: &&gpui::Quad| quad.bounds.intersect(&quad.content_mask.bounds);
            quads
                .filter(|quad| seen(quad).contains(&at))
                .copied()
                .collect()
        })
    }

    fn grounds_at(
        at: (f32, f32),
        opened: &mut Opened,
    ) -> Vec<gpui::Hsla> {
        let quads = quads_at(at, opened).into_iter();
        quads
            .filter(|quad| quad.corner_radii.top_right.0 <= 0.0)
            .filter_map(|quad| quad.background.as_solid())
            .collect()
    }

    fn has_only_its_ground(
        (page, pulled): (&'static str, f32),
        opened: &mut Opened,
    ) -> bool {
        opened.change(|view, window, cx| view.follow(pulled, window, cx));
        let left = f32::from(opened.bounds(page).left());
        let [edge, inside] = [0.5, 40.0].map(|from| {
            let quads = quads_at((left + from, 400.0), opened);
            quads.last().and_then(|quad| quad.background.as_solid())
        });
        edge.is_some() && edge == inside
    }

    #[gpui::test]
    fn a_round_page_has_nothing_on_its_edge_but_its_ground(cx: &mut TestAppContext) {
        use Page::{Code, Thread, Threads};
        const PAGES: Gesture = Gesture::Deeper(Layer::Pages);
        type Case = (Page, Gesture, &'static str, [f32; 2]);
        const CASES: [Case; 4] = [
            (Threads, Gesture::Strip, "page-threads", [20.0, 88.0]),
            (Threads, PAGES, "page-thread", [-60.0, -300.0]),
            (Thread, PAGES, "page-code", [-60.0, -300.0]),
            (Code, PAGES, "page-files", [-60.0, -300.0]),
        ];
        let modes = [ui::ThemeMode::Light, ui::ThemeMode::Dark];
        for (mode, (from, slide, moved, pulls)) in modes
            .into_iter()
            .flat_map(|mode| CASES.map(|case| (mode, case)))
        {
            let mut opened = opening((from, slide), mode, cx);
            let plain = pulls.map(|by| has_only_its_ground((moved, by), &mut opened));
            assert_eq!(plain, [true; 2], "{moved} {mode:?}");
        }
    }

    fn opening(
        (page, slide): (Page, Gesture),
        mode: ui::ThemeMode,
        cx: &mut TestAppContext,
    ) -> Opened {
        let mut opened = open(cx, (page, px(PHONE)));
        opened.change(|view, window, cx| {
            Theme::app(cx).with_mode(mode).install(cx);
            view.follow_look(window, cx);
            view.begin(slide, window, cx);
        });
        opened
    }

    #[gpui::test]
    fn the_round_corners_of_the_code_show_the_drawer(cx: &mut TestAppContext) {
        let pulls = [20.0, 60.0, 201.0, 340.0, PHONE - 50.0];
        let modes = [ui::ThemeMode::Light, ui::ThemeMode::Dark];
        for (mode, pulled) in modes
            .into_iter()
            .flat_map(|mode| pulls.map(|by| (mode, by)))
        {
            let code = (Page::Code, Gesture::Deeper(Layer::Pages));
            let mut opened = opening(code, mode, cx);
            opened.change(|view, window, cx| view.follow(-pulled, window, cx));
            let code = f32::from(opened.bounds("page-code").right());
            let drawer = grounds_at((PHONE - 2.0, 400.0), &mut opened);
            let beside = [(code - 1.0, 1.0), (code - 1.0, 873.0), (code + 0.5, 400.0)];
            let seen = beside.map(|at| grounds_at(at, &mut opened));
            assert_eq!(seen, [(); 3].map(|()| drawer.clone()), "{mode:?}, {pulled}");
        }
    }
}
