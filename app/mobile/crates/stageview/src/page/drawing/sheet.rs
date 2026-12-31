use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use stage::{Page, Scene};
use ui::{ReadPart, Readable as _, Surface, Theme};
use webview::Touches;

use crate::page::body::Body;
use crate::page::part::part;
use crate::page::standing::Standing;
use crate::stage_view::StageView;
use crate::stage_view::draw::seen::Seen;
use crate::stage_view::moves::moment;

const CLOSE_FILES: &str = "close-files";
const HAIRLINE: f32 = 1.0;

impl StageView {
    pub(crate) fn sheet(
        &mut self,
        (seen, scene): (Seen, &Scene),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let id = part("page", seen.page);
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let ground = self.filled(seen.page, cx).ground.clone();
        let page = div()
            .debug_selector(move || id.to_string())
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(seen.x - seen.from))
            .w(px(seen.width))
            .child(ground)
            .child(over().bg(palette.pane_chrome_bg()))
            .child(self.contents((seen, scene), window, cx))
            .when(seen.x > 0.0, |page| {
                page.child(over().right_auto().w(px(HAIRLINE)).bg(palette.border()))
            })
            .when(seen.shade > 0.0, |page| {
                page.child(over().bg(gpui::black().opacity(seen.shade)))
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

    fn contents(
        &mut self,
        (seen, scene): (Seen, &Scene),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let filling = self.filled(seen.page, cx).filling.clone();
        let web = filling.body.web().filter(|_| !self.is_covered());
        if let Some(page) = web {
            let touches = self.touches_of(seen.page);
            page.update(cx, |page, cx| page.darken(seen.shade, cx));
            page.update(cx, |page, cx| page.set_touches(touches, cx));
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
        let bar = self.bar((seen.page, filling.header.as_ref()), window, cx);
        div()
            .relative()
            .flex()
            .flex_col()
            .size_full()
            .pt(self.top(window))
            .pb(self.keyboard())
            .children(bar)
            .child(div().relative().flex_1().min_h_0().children(body))
    }

    fn standing(
        &self,
        (seen, scene): (Seen, &Scene),
        window: &Window,
        cx: &App,
    ) -> Standing {
        Standing {
            level: self.stage().level(),
            levels: scene.levels.clone(),
            x: seen.x,
            share_of_the_thread: self.stage().share_of_the_thread(moment(window, cx)),
            top: self.top(window),
            bottom: window.insets().safe_area.bottom,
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

    fn is_open_beneath(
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
        let part = ReadPart::button(CLOSE_FILES, "Close the files sidebar");
        self.is_open_beneath(page).then(|| {
            over()
                .id(CLOSE_FILES)
                .debug_selector(|| CLOSE_FILES.into())
                .occlude()
                .readable(part)
                .on_click(open)
                .into_any_element()
        })
    }
}

fn over() -> Div {
    div().absolute().inset_0()
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::TestAppContext;
    use stage::{Gesture, Layer};

    use super::*;
    use crate::test_support::list::List;
    use crate::test_support::opened::{Opened, open};
    use crate::test_support::web::{Web, web};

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
            let (page, seen) = *web.places().last().unwrap();
            assert_eq!(page.left(), left, "{travelled}");
            assert_eq!(page.size.width, px(PHONE));
            assert_eq!(seen.right(), px(PHONE));
        }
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
        let (_, seen) = *web.places().last().unwrap();
        assert_eq!(seen.right(), code);
        assert!(web.shades().last().is_some_and(|shade| *shade > 0.0));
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
}
