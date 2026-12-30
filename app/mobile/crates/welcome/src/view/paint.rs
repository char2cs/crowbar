mod drawing;
mod easel;
mod lens;
mod look;
mod page;
pub(crate) mod papers;
pub(crate) mod part;

use std::time::Instant;

use gpui::{
    AnyElement, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Styled as _, Window, div,
};
use gradient::SpaceTheme;
use ui::Theme;

use crate::journey::pose::Pose;
use crate::journey::step::Step;
use crate::journey::stop_of;
use crate::parts::space::Space;
use crate::view::View;
use crate::view::ending::Ending;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::easel::Easel;
use crate::view::paint::look::Look;
use crate::view::paint::part::scene::Scene;

const SCENES_GO: f32 = 2.4;
const PAPER_COMES: f32 = 1.6;

impl View {
    pub(in crate::view) fn painted(
        &self,
        now: Instant,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let whole = div().size_full().relative().overflow_hidden();
        if self.ending == Ending::Over {
            return whole;
        }
        let spaces = self.arrived(cx).unwrap_or_default();
        let theme = Theme::of(window, cx);
        let look = Look::of(theme, &SpaceTheme::default());
        let easel = Easel {
            pose: self.journey.pose(now),
            layout: self.layout(window, now, cx),
            entrance: self.entrance(now, cx),
            sights: self.sights.clone(),
            theme,
            now,
        };
        self.papers.show(&theme, self.theme_of(&spaces), cx);
        let sheets = self.papers.sheets(Self::paper_shares(&easel.pose, &spaces));
        let away = easel.pose.gone().mul_add(-SCENES_GO, 1.0).max(0.0);
        let scenes = div().absolute().inset_0().opacity(away);
        whole
            .occlude()
            .font_family(look.text)
            .text_color(look.ink)
            .children(sheets)
            .child(self.back_button(&easel, &look, cx))
            .child(scenes.children(self.scenes(&easel, &look, cx)))
            .child(self.lens(&easel, &look, cx))
    }

    fn theme_of(
        &self,
        spaces: &[Space],
    ) -> SpaceTheme {
        let picked = spaces.get(self.picked(spaces));
        picked.map_or_else(SpaceTheme::default, |space| space.theme.clone())
    }

    fn paper_shares(
        pose: &Pose,
        spaces: &[Space],
    ) -> (f32, f32) {
        let has_colors = f32::from(u8::from(!spaces.is_empty()));
        let colored = pose.share_of(&[Step::Spaces]) * has_colors;
        let open = (pose.open * PAPER_COMES).min(1.0);
        let there = open * (1.0 - pose.land);
        (
            (1.0 - colored) * there,
            f32::from(u8::from(colored > 0.0)) * there,
        )
    }

    fn scenes(
        &self,
        easel: &Easel,
        look: &Look,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let steps = self.journey.steps().iter().enumerate();
        let scenes = steps.map(|(at, step)| Scene {
            step: *step,
            distance: stop_of(at) - easel.pose.page,
            is_current: *step == self.journey.step() && self.ending == Ending::Open,
        });
        let seen: Vec<Scene> = scenes.filter(|scene| scene.is_seen()).collect();
        let drawn = seen.into_iter().map(|scene| {
            let drawing = Drawing { scene, easel, look };
            let sheet = div().absolute().inset_0();
            sheet.children(self.page(&drawing, cx)).into_any_element()
        });
        drawn.collect()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Context, TestAppContext};

    use crate::view::View;
    use crate::view::test_support::opened::Opened;

    fn shares(
        view: &View,
        cx: &mut Context<'_, View>,
    ) -> (f32, f32) {
        let pose = view.journey.pose(cx.background_executor().now());
        View::paper_shares(&pose, &view.arrived(cx).unwrap_or_default())
    }

    #[gpui::test]
    fn the_colors_come_with_the_first_space(cx: &mut TestAppContext) {
        type Shares = (f32, f32);
        const CASES: [(&[&str], Shares); 2] = [(&[], (1.0, 0.0)), (&["Home"], (0.0, 1.0))];
        let opened = Opened::connected(&[], cx);
        for (names, wanted) in CASES {
            opened.shelf.has(names);
            let shares = opened.view.update(opened.cx, |view, cx| shares(view, cx));
            assert_eq!(shares, wanted, "{names:?}");
        }
    }
}
