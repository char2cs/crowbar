pub(crate) mod cover;
mod reading;
pub(crate) mod seen;
pub(crate) mod waiting;

use gpui::{
    AnyElement, App, Bounds, Context, InteractiveElement as _, IntoElement, ParentElement as _,
    Pixels, Point, Render, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use sidebar::HostId;
use stage::{Page, Scene};
use ui::{Fingertip, ReadPart, Readable as _, Surface, Theme};

use crate::stage_view::StageView;
use crate::stage_view::draw::cover::Cover;
use crate::stage_view::draw::seen::Seen;

pub(crate) const SHUT_STRIP: &str = "shut-strip";

impl StageView {
    #[must_use]
    pub fn scene(
        &self,
        window: &Window,
        cx: &App,
    ) -> Scene {
        let mut stage = self.stage;
        stage.scene(self.moment(window, cx))
    }

    #[must_use]
    pub fn is_moving(
        &self,
        window: &Window,
        cx: &App,
    ) -> bool {
        self.stage.is_moving(self.moment(window, cx))
    }

    #[must_use]
    pub fn host_at(
        &self,
        at: Point<Pixels>,
    ) -> Option<(HostId, Bounds<Pixels>)> {
        self.host_frames.under(at)
    }

    fn hide_all_but(
        &self,
        seen: &[Seen],
        cx: &mut Context<'_, Self>,
    ) {
        let is_seen = |page: Page| seen.iter().any(|seen| seen.page == page);
        let unseen = self.slots.iter().filter(|(page, _)| !is_seen(**page));
        unseen.for_each(|(_, slot)| slot.hide_web(cx));
    }

    fn covered(
        &mut self,
        (cover, scene): (&dyn Cover, &Scene),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let below = cover.lets_through(cx);
        let below = below.then(|| self.pane(scene, window, cx));
        self.hide_all_but(&[], cx);
        let cover = div()
            .debug_selector(|| "cover".into())
            .absolute()
            .inset_0()
            .child(cover.view());
        let below = below.into_iter().flatten();
        below.chain([cover.into_any_element()]).collect()
    }

    fn pane(
        &mut self,
        scene: &Scene,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let width = window.viewport_size().width.into();
        let seen = Seen::from_bottom_to_top(scene, width);
        self.hide_all_but(&seen, cx);
        let rail = (scene.push > 0.0).then(|| self.rail(scene.push, window, cx));
        let sheets: Vec<_> = seen
            .into_iter()
            .flat_map(|seen| {
                let sheet = self.sheet((seen, scene), window, cx);
                Self::shadow(&seen).into_iter().chain([sheet])
            })
            .map(IntoElement::into_any_element)
            .collect();
        let shut = self.way_to_shut(scene.push, cx);
        let rail = rail.map(IntoElement::into_any_element);
        rail.into_iter().chain(sheets).chain(shut).collect()
    }

    pub(crate) fn top(
        &self,
        window: &Window,
    ) -> Pixels {
        self.safe_area(window).top
    }

    fn way_to_shut(
        &self,
        push: f32,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let shut = cx.listener(|this, _, window, cx| this.shut_strip(window, cx));
        let part = ReadPart::button(SHUT_STRIP, "Close the hosts");
        self.stage.shows_strip().then(|| {
            div()
                .id(SHUT_STRIP)
                .debug_selector(|| SHUT_STRIP.into())
                .absolute()
                .inset_0()
                .left(px(push))
                .occlude()
                .readable(part)
                .on_click(shut)
                .into_any_element()
        })
    }
}

impl Render for StageView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.host_frames().forget();
        let moment = self.moment(window, cx);
        if self.stage.is_moving(moment) {
            window.request_animation_frame();
        }
        let scene = self.stage.scene(moment);
        let shown = match self.cover.clone() {
            Some(cover) => self.covered((&*cover, &scene), window, cx),
            None => self.pane(&scene, window, cx),
        };
        let theme = Theme::of(window, cx);
        div()
            .relative()
            .size_full()
            .overflow_hidden()
            .font_family(theme.ui_family())
            .text_color(theme.palette(Surface::Window).foreground())
            .child(self.ground.clone())
            .children(self.waiting_place(window, cx))
            .children(shown)
            .child(Fingertip::feel())
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{AnyView, AppContext as _, Entity, TestAppContext};
    use sheet::GlassButton;

    use super::*;
    use crate::test_support::opened::open;
    use crate::test_support::web::web;

    struct Welcome;

    impl Render for Welcome {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().debug_selector(|| "welcome".into()).size_full()
        }
    }

    struct Over(Entity<Welcome>, Cell<bool>);

    impl Cover for Over {
        fn view(&self) -> AnyView {
            self.0.clone().into()
        }

        fn lets_through(
            &self,
            _: &App,
        ) -> bool {
            self.1.get()
        }

        fn buttons(
            &self,
            _: &Window,
            _: &App,
        ) -> Vec<GlassButton> {
            Vec::new()
        }

        fn leave(
            &self,
            _: &mut App,
        ) {
        }
    }

    #[gpui::test]
    fn a_cover_has_the_whole_screen_and_hides_web_pages(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(1210.0)));
        let web = web();
        opened.change(|view, _, cx| view.fill(Page::Thread, web.filling(cx), cx));
        let over = opened
            .window
            .update(|_, cx| Over(cx.new(|_| Welcome), Cell::new(false)));
        let over = Rc::new(over);
        let cover = Rc::clone(&over);
        opened.change(|view, _, cx| view.cover(Some(cover), cx));
        assert_eq!(opened.bounds("welcome").size.width, px(1210.0));
        assert!(opened.window.debug_bounds("page-thread").is_none());
        over.1.set(true);
        opened.change(|_, _, cx| cx.notify());
        assert!(opened.window.debug_bounds("page-thread").is_some());
        assert!(!web.is_shown());
        opened.change(|view, _, cx| view.cover(None, cx));
        assert!(web.is_shown());
    }
}
