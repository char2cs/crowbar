use gpui::{
    App, Entity, InteractiveElement, IntoElement, ParentElement, Pixels, Point, RenderOnce, Styled,
    Window, div,
};
use ui::{Float, Portal, Surface, Theme, layer};

use crate::tabbar::strip::strip_state::StripState;
use crate::tabbar::tab::end::close_button::resting_end;
use crate::tabbar::tab::face::tab_face::TabFace;
use crate::tabbar::tab::strip_tab::StripTab;

const LIFTED: &str = "lifted";

#[derive(IntoElement)]
pub(crate) struct TabGhost {
    face: TabFace,
    at: Point<Pixels>,
}

impl TabGhost {
    pub(crate) fn lifted(
        tabs: &[StripTab],
        strip: &Entity<StripState>,
        cx: &App,
    ) -> Option<Self> {
        let (from, at) = strip.read(cx).drag.as_ref()?.held()?;
        let face = tabs.get(from)?.face();
        Some(Self { face, at })
    }
}

impl RenderOnce for TabGhost {
    fn render(
        self,
        _window: &mut Window,
        _cx: &mut App,
    ) -> impl IntoElement {
        let Self { face, at } = self;
        let build = move |window: &mut Window, cx: &mut App| {
            let theme = Theme::of(window, cx);
            let palette = &theme.palette(Surface::Window);
            let end = resting_end(face.state, face.end, palette);
            div()
                .absolute()
                .left(at.x)
                .top(at.y)
                .rounded(ui::radius::MD)
                .bg(palette.background())
                .occlude()
                .child(face.frame(LIFTED, end, &theme))
        };
        Portal::window("strip-tab-ghost", build)
            .float(Float::Drag)
            .priority(layer::TOOLTIP)
    }
}

ui::opaque_debug!(TabGhost);

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Context, Render, TestAppContext, point, px};
    use protocol::PaneId;
    use ui::{Motion, Theme};

    use super::*;
    use crate::tabbar::action::tab_action::TabAction;
    use crate::tabbar::action::tab_actions::TabActions;
    use crate::tabbar::look::tab_look::TabLook;
    use crate::tabbar::tab::end::tab_end::TabEnd;
    use crate::tabbar::tab::tab_state::TabState;

    fn tab(
        look: &TabLook,
        (state, end): (TabState, TabEnd),
    ) -> StripTab {
        let nothing: TabAction = Rc::new(|_, _| {});
        let actions = TabActions {
            select: Rc::clone(&nothing),
            close: Rc::clone(&nothing),
            remove: nothing,
            keep: None,
        };
        StripTab {
            pane: PaneId::new("a").expect("id"),
            look: look.clone(),
            state,
            end,
            menu: Rc::new(|_| Rc::from(Vec::new())),
            actions,
            ringed: false,
        }
    }

    struct Pair {
        look: TabLook,
        shape: (TabState, TabEnd),
    }

    impl Render for Pair {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let seated = tab(&self.look, self.shape);
            let ghost = TabGhost {
                face: seated.face(),
                at: point(px(40.0), px(100.0)),
            };
            div().flex().child(seated).child(ghost)
        }
    }

    #[gpui::test]
    fn the_lifted_tab_is_drawn_as_the_tab_it_was_lifted_from(cx: &mut TestAppContext) {
        let file = TabLook::plain("main.rs").at_path("src/main.rs");
        let cases = [
            ("idle", file.clone(), (TabState::Idle, TabEnd::Close)),
            ("active", file.clone(), (TabState::Active, TabEnd::Close)),
            (
                "unsaved",
                file.clone().unsaved(),
                (TabState::Idle, TabEnd::Close),
            ),
            (
                "pinned",
                file.clone().previewed(),
                (TabState::Active, TabEnd::Unpin),
            ),
            (
                "locked",
                file.read_only("locked"),
                (TabState::Active, TabEnd::Close),
            ),
        ];
        themed(cx);
        for (name, look, shape) in cases {
            let (_, window) = cx.add_window_view(move |_, _| Pair { look, shape });
            window.run_until_parked();
            let seated = window.debug_bounds("strip-tab-frame-a");
            let lifted = window.debug_bounds("strip-tab-frame-lifted");
            let size = |bounds: Option<gpui::Bounds<Pixels>>| bounds.map(|bounds| bounds.size);
            assert!(seated.is_some(), "{name}: seated");
            assert_eq!(size(lifted), size(seated), "{name}: same tab");
            let origin = lifted.map(|bounds| bounds.origin);
            assert_eq!(origin, Some(point(px(40.0), px(100.0))), "{name}: held");
            let backing =
                lifted.and_then(|bounds| window.update(|window, _| backing(window, bounds)));
            let ground = Theme::default().palette(Surface::Window).background();
            assert_eq!(backing, Some((ground, ui::radius::MD)), "{name}: opaque");
        }
    }

    fn themed(cx: &mut TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            Theme::default().install(cx);
            cx.set_global(Motion::default());
        });
    }

    fn backing(
        window: &mut Window,
        frame: gpui::Bounds<Pixels>,
    ) -> Option<(gpui::Hsla, Pixels)> {
        let scale = window.scale_factor();
        let quads = window.painted_quads().into_iter();
        let under = quads.filter(|quad| quad.bounds == frame.scale(scale));
        let solid = under.filter_map(|quad| Some((quad.background.as_solid()?, quad.corner_radii)));
        let opaque = solid.filter(|(fill, _)| fill.a >= 1.0);
        let rounded = opaque.map(|(fill, radii)| (fill, px(radii.top_left.as_f32() / scale)));
        rounded.max_by(|(_, a), (_, b)| a.as_f32().total_cmp(&b.as_f32()))
    }
}
