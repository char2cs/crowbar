use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use stage::Page;
use ui::{PartRole, Readable as _, Surface, Theme};

use crate::page::body::Body;
use crate::page::spot::Spot;
use crate::stage_view::StageView;
use crate::stage_view::seen::Seen;

const CLOSE_FILES: &str = "close-files";
const HAIRLINE: f32 = 1.0;

impl StageView {
    pub(crate) fn sheet(
        &mut self,
        seen: Seen,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let id = seen.spot.id("page");
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let ground = self.filled(seen.spot, cx).ground.clone();
        let page = div()
            .debug_selector(move || id.to_string())
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(seen.x - seen.from))
            .w(px(seen.width))
            .child(ground)
            .child(over().bg(palette.pane_chrome_bg()))
            .child(self.contents(seen, window, cx))
            .when(seen.x > 0.0, |page| {
                page.child(over().right_auto().w(px(HAIRLINE)).bg(palette.border()))
            })
            .when(seen.shade > 0.0, |page| {
                page.child(over().bg(gpui::black().opacity(seen.shade)))
            })
            .children(self.way_to_code(seen.spot, cx));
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
        seen: Seen,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let filling = self.filled(seen.spot, cx).filling.clone();
        let bar = self.bar((seen.spot, filling.header.as_ref()), window, cx);
        let body = match filling.body {
            Body::Empty => None,
            Body::View(view) => Some(view.into_any_element()),
            Body::Web(page) => {
                page.update(cx, |page, _| page.darken(seen.shade));
                Some(page.into_any_element())
            },
        };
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

    fn way_to_code(
        &self,
        spot: Spot,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let is_open_beneath = spot == Spot::Code
            && self.stage().opened() == Page::Files
            && self.stage().shows_back(Page::Files);
        let open = cx.listener(|this, _, window, cx| this.open(Page::Code, window, cx));
        let label = "Close the files sidebar".into();
        let part = (CLOSE_FILES.into(), label, PartRole::Button);
        is_open_beneath.then(|| {
            over()
                .id(CLOSE_FILES)
                .debug_selector(|| CLOSE_FILES.into())
                .occlude()
                .readable(part, cx)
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
    use gpui::TestAppContext;
    use stage::{Gesture, Layer};

    use super::*;
    use crate::test_support::opened::{Opened, open};
    use crate::test_support::web::{Web, web};

    const PHONE: f32 = 402.0;

    fn with_a_web_page(
        spot: Spot,
        opened: &mut Opened,
    ) -> Web {
        let web = web();
        opened.change(|view, _, cx| view.fill(spot, web.filling(cx), cx));
        web
    }

    #[gpui::test]
    fn a_web_page_slides_with_its_page_in_the_same_frame(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(PHONE)));
        let web = with_a_web_page(Spot::Thread, &mut opened);
        assert_eq!(web.placement(), None, "an unseen page is not placed");
        opened.change(|view, window, cx| {
            view.begin(Gesture::Deeper(Layer::Pages), window, cx);
        });
        for travelled in [-60.0, -200.0, -120.0] {
            opened.change(|view, window, cx| view.follow(travelled, window, cx));
            let left = opened.bounds("page-thread").left();
            let placed = web.placement().unwrap();
            assert_eq!(placed.page.x, f64::from(left), "{travelled}");
            assert_eq!(placed.page.width, f64::from(PHONE));
            assert_eq!(placed.clip.x + placed.clip.width, f64::from(PHONE));
        }
    }

    #[gpui::test]
    fn a_web_page_under_another_is_cut_and_darkened(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(PHONE)));
        let web = with_a_web_page(Spot::Thread, &mut opened);
        opened.change(|view, window, cx| {
            view.begin(Gesture::Deeper(Layer::Pages), window, cx);
        });
        opened.change(|view, window, cx| view.follow(-150.0, window, cx));
        let code = opened.bounds("page-code").left();
        let placed = web.placement().unwrap();
        assert_eq!(placed.clip.x + placed.clip.width, f64::from(code));
        assert!(web.shades().last().is_some_and(|shade| *shade > 0.0));
    }
}
