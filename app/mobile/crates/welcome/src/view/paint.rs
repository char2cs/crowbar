mod drawing;
mod easel;
pub(crate) mod ground;
pub(crate) mod lens;
mod look;
mod page;
pub(crate) mod part;

use std::time::Instant;

use backdrop::conditions_of;
use gpui::{
    AnyElement, App, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Styled as _, Window, div,
};
use gradient::{Scheme, SpaceTheme, Tint};
use ui::{Appearance, Theme};

use crate::journey::pose::Pose;
use crate::journey::step::Step;
use crate::journey::stop_of;
use crate::parts::space::Space;
use crate::view::View;
use crate::view::ending::Ending;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::easel::Easel;
use crate::view::paint::look::Look;
use crate::view::paint::part::fitting::Fitting;
use crate::view::paint::part::scene::Scene;

const SCENES_GO: f32 = 2.4;
const GROUND_COMES: f32 = 1.6;
const MOSTLY: f32 = 0.5;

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
            theme,
            now,
            fitting: Fitting::of(window, theme.ui_scale()),
            typed: self.typed.clone(),
        };
        let space = self.theme_of(&spaces);
        let shares = Self::ground_shares(&easel.pose, &space);
        self.ground.show(&theme, &space, cx);
        let sheets = self.ground.sheets(&theme, shares);
        let away = easel.pose.gone().mul_add(-SCENES_GO, 1.0).max(0.0);
        let scenes = div().absolute().inset_0().opacity(away);
        whole
            .occlude()
            .font_family(look.text)
            .text_color(look.ink)
            .children(sheets)
            .children(self.room_of_the_button(easel.layout))
            .child(scenes.children(self.scenes(&easel, &look, cx)))
            .child(self.lens(&easel, &look, cx))
    }

    pub fn ground(
        &self,
        cx: &App,
    ) -> Appearance {
        let theme = Theme::app(cx);
        let spaces = self.arrived(cx).unwrap_or_default();
        let pose = self.journey.pose(cx.background_executor().now());
        let space = self.theme_of(&spaces);
        let (plain, colors) = Self::ground_shares(&pose, &space);
        if colors - plain < MOSTLY {
            return theme.appearance();
        }
        let tint = Tint::of(&space, conditions_of(&theme));
        match tint.chrome() {
            Scheme::Light => Appearance::Light,
            Scheme::Dark => Appearance::Dark,
        }
    }

    fn theme_of(
        &self,
        spaces: &[Space],
    ) -> SpaceTheme {
        let picked = spaces.get(self.picked(spaces));
        picked.map_or_else(SpaceTheme::default, |space| space.theme.clone())
    }

    fn ground_shares(
        pose: &Pose,
        space: &SpaceTheme,
    ) -> (f32, f32) {
        let has_colors = f32::from(u8::from(space.color_count() > 0));
        let colored = pose.share_of(&[Step::Spaces]) * has_colors;
        let open = (pose.open * GROUND_COMES).min(1.0);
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
    use gpui::TestAppContext;
    use gradient::{Backing, Conditions};
    use ui::ThemeMode;

    use super::*;
    use crate::view::test_support::opened::Opened;

    const STEPS: [Step; 6] = [
        Step::Welcome,
        Step::Scan,
        Step::Address,
        Step::Print,
        Step::Code,
        Step::Spaces,
    ];

    #[gpui::test]
    fn every_step_stands_on_the_page_of_a_space_without_a_theme(cx: &mut TestAppContext) {
        let mut opened = Opened::connected(&["Home"], cx);
        let steps = [ThemeMode::Light, ThemeMode::Dark].map(|mode| STEPS.map(|step| (mode, step)));
        for (mode, step) in steps.into_iter().flatten() {
            let install = |cx: &mut App| Theme::app(cx).with_mode(mode).install(cx);
            opened.cx.update(|_, cx| install(cx));
            opened.go_on_to(step);
            let page = opened.page();
            assert_eq!(opened.grounds(), [page], "{step:?} in {mode:?}");
        }
    }

    const STRONG: f64 = 0.8;

    fn colored(ground: Scheme) -> SpaceTheme {
        let mut found = gradient::pages().iter().flatten().map(|preset| {
            let mut theme = SpaceTheme::default();
            theme.field_mut().apply(preset);
            theme.set_opacity(STRONG);
            theme
        });
        let light = Conditions::new(Scheme::Light, Backing::Opaque);
        let is_wanted = |theme: &SpaceTheme| Tint::of(theme, light).chrome() == ground;
        found.find(is_wanted).expect("such a preset")
    }

    #[gpui::test]
    fn it_stands_on_the_page_until_a_space_shows_its_colors(cx: &mut TestAppContext) {
        let mut opened = Opened::connected(&["Home"], cx);
        opened.settle();
        let light = |cx: &mut App| Theme::app(cx).with_mode(ThemeMode::Light).install(cx);
        opened.cx.update(|_, cx| light(cx));
        for (scheme, ground) in [
            (Scheme::Dark, Appearance::Dark),
            (Scheme::Light, Appearance::Light),
        ] {
            opened.shelf.has_wearing(&["Home"], &colored(scheme));
            opened.settle();
            let found = opened.view.read_with(opened.cx, View::ground);
            assert_eq!(found, ground, "a space of its own colors");
            let page = opened.page();
            let grounds = opened.grounds();
            assert!(!grounds.contains(&page), "{scheme:?}: {grounds:?}");
        }
        opened.shelf.has_wearing(&["Home"], &colored(Scheme::Dark));
        opened.stand_at(Step::Scan);
        for (mode, ground) in [
            (ThemeMode::Light, Appearance::Light),
            (ThemeMode::Dark, Appearance::Dark),
        ] {
            let worn = |cx: &mut App| Theme::app(cx).with_mode(mode).install(cx);
            opened.cx.update(|_, cx| worn(cx));
            let found = opened.view.read_with(opened.cx, View::ground);
            assert_eq!(found, ground, "the page in {mode:?}");
        }
    }
}
