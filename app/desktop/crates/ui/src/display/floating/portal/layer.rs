use std::rc::Rc;

use gpui::{
    AnyElement, App, Bounds, IntoElement, ParentElement, Pixels, Point, Styled, Window, anchored,
    canvas, deferred, div, point, px,
};

use crate::display::floating::portal::reach::Reach;
use crate::foundation::Theme;

pub(crate) type Build = Rc<dyn Fn(&mut Window, &mut App) -> AnyElement>;

#[derive(Clone)]
pub(crate) struct Layer {
    pub(crate) reach: Reach,
    pub(crate) priority: usize,
    pub(crate) build: Build,
    pub(crate) bounds: Bounds<Pixels>,
}

impl Layer {
    pub(crate) fn paint(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        if let Reach::Window | Reach::Cover = self.reach {
            let content = (self.build)(window, cx);
            return div().absolute().inset_0().child(content).into_any_element();
        }
        let content = (self.build)(window, cx);
        div()
            .absolute()
            .left(self.bounds.origin.x)
            .top(self.bounds.origin.y)
            .w(self.bounds.size.width)
            .h(self.bounds.size.height)
            .child(content)
            .into_any_element()
    }

    pub(crate) fn inline(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        if let Reach::Here = self.reach {
            return self.deferred_here();
        }
        let content = (self.build)(window, cx);
        if let Reach::Lifted = self.reach {
            let ink = Theme::of(window, cx).ink();
            return div().text_color(ink).child(content).into_any_element();
        }
        let viewport = window.viewport_size();
        let cover = div()
            .relative()
            .w(viewport.width)
            .h(viewport.height)
            .child(content);
        let cover = anchored().position(window_origin()).child(cover);
        if let Reach::Cover = self.reach {
            return cover.into_any_element();
        }
        deferred(cover)
            .with_priority(self.priority)
            .into_any_element()
    }
}

impl Layer {
    fn deferred_here(&self) -> AnyElement {
        let (build, priority) = (Rc::clone(&self.build), self.priority);
        canvas(
            move |bounds: Bounds<Pixels>, window, cx| {
                let sized = div()
                    .w(bounds.size.width)
                    .h(bounds.size.height)
                    .child(build(window, cx));
                let mut content = deferred(sized).with_priority(priority).into_any_element();
                content.prepaint_as_root(bounds.origin, bounds.size.into(), window, cx);
                content
            },
            |_, mut content, window, cx| content.paint(window, cx),
        )
        .absolute()
        .size_full()
        .into_any_element()
    }
}

fn window_origin() -> Point<Pixels> {
    point(px(0.0), px(0.0))
}

#[cfg(test)]
mod tests {
    use gpui::{InteractiveElement, TestAppContext};

    use super::*;
    use crate::Portal;
    use crate::foundation::{Icon, IconName};
    use crate::testing::newest_window;
    use crate::testing::test_support::floats::floated;
    use crate::testing::test_support::probe::{inks, open, open_floating};

    const OFFSET: f32 = 24.0;

    fn layer(reach: Reach) -> Layer {
        let build: Build = Rc::new(|_, _| {
            div()
                .w(px(30.0))
                .h(px(10.0))
                .debug_selector(|| "floated".into())
                .into_any_element()
        });
        Layer {
            reach,
            priority: 0,
            build,
            bounds: Bounds::default(),
        }
    }

    fn slotted(
        reach: Reach,
        window: &mut Window,
        cx: &mut App,
    ) -> gpui::Div {
        let slot = div()
            .relative()
            .w(px(40.0))
            .h(px(20.0))
            .child(layer(reach).inline(window, cx));
        div().pl(px(OFFSET)).pt(px(OFFSET)).child(slot)
    }

    #[gpui::test]
    fn each_reach_paints_the_layer_where_it_says(cx: &mut TestAppContext) {
        let cases = [
            ("here, at its slot", Reach::Here, OFFSET),
            ("lifted, at its slot", Reach::Lifted, OFFSET),
            ("window, from the window origin", Reach::Window, 0.0),
            ("cover, from the window origin", Reach::Cover, 0.0),
        ];
        for (case, reach, expected) in cases {
            let window = open(cx, move |window, cx| slotted(reach, window, cx));
            let painted = window.debug_bounds("floated").unwrap_or_default();
            assert_eq!(painted.origin, point(px(expected), px(expected)), "{case}");
        }
    }

    fn lifted_icon(
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        let build: Build = Rc::new(|_, _| Icon::new(IconName::Plus).into_any_element());
        let lifted = Layer {
            build,
            ..layer(Reach::Lifted)
        };
        lifted.inline(window, cx)
    }

    #[gpui::test]
    fn what_names_no_colour_in_a_lifted_layer_takes_the_theme_s_ink(cx: &mut TestAppContext) {
        let window = open(cx, lifted_icon);
        let ink = window.update(|window, cx| Theme::of(window, cx).ink());
        assert_eq!(inks(window), [ink]);
    }

    #[gpui::test]
    fn a_window_layer_covers_the_float_window_from_its_origin(cx: &mut TestAppContext) {
        let mut owner = open_floating(cx, |_, _| Portal::window("p", |_, _| floated()));
        let mut top = newest_window(&mut owner);
        let painted = top.debug_bounds("floated").unwrap_or_default();
        assert_eq!(painted.origin, window_origin());
    }
}
