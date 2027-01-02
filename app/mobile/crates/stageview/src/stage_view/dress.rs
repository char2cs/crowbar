use gpui::{Context, Window};
use gradient::{Conditions, SpaceTheme};
use ui::{SpaceLook, Theme};

use crate::stage_view::StageView;
use crate::stage_view::filled::Filled;
use stage::Page;

impl StageView {
    #[must_use]
    pub fn worn(&self) -> (&SpaceTheme, Option<&SpaceTheme>) {
        match &self.blend {
            Some(([below, above], _)) => (below, Some(above)),
            None => (&self.theme, None),
        }
    }

    #[must_use]
    pub fn come(&self) -> f32 {
        self.blend.as_ref().map_or(0.0, |(_, come)| *come)
    }

    pub fn wear(
        &mut self,
        theme: SpaceTheme,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.theme = theme;
        self.put_on(window, cx);
        cx.notify();
    }

    pub fn blend(
        &mut self,
        blend: Option<([SpaceTheme; 2], f32)>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.blend != blend {
            self.blend = blend;
            self.put_on(window, cx);
        }
    }

    fn put_on(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let conditions = backdrop::conditions_of(&Theme::app(cx));
        let look = self.look(conditions);
        Theme::wear(window.window_handle().window_id(), look, cx);
        self.paint_the_grounds(conditions, cx);
    }

    fn look(
        &self,
        conditions: Conditions,
    ) -> SpaceLook {
        let tint = |theme| backdrop::solved(theme, conditions);
        let own = SpaceLook::new(tint(&self.theme));
        let Some(([left, right], come)) = &self.blend else {
            return own;
        };
        if self.theme == *right {
            return own.crossfading_from(tint(left), *come);
        }
        own.crossfading_from(tint(right), 1.0 - come)
    }

    fn paint_the_grounds(
        &self,
        conditions: Conditions,
        cx: &mut Context<'_, Self>,
    ) {
        let slots = self.slots.values().filter_map(|slot| slot.ground.as_ref());
        for ground in slots.chain([&self.ground]) {
            ground.update(cx, |ground, cx| match &self.blend {
                Some((ends, come)) => ground.blend(ends, (*come, conditions), cx),
                None => ground.show(&self.theme, conditions, cx),
            });
        }
    }

    pub fn follow_look(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.wear(self.theme.clone(), window, cx);
    }

    pub(crate) fn filled(
        &mut self,
        page: Page,
        cx: &mut Context<'_, Self>,
    ) -> &mut Filled {
        let look = (&self.theme, backdrop::conditions_of(&Theme::app(cx)));
        let make = || Filled::empty(page, look, cx);
        self.slots.entry(page).or_insert_with(make)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Hsla, TestAppContext, px};
    use ui::{Surface, ThemeMode};

    use super::*;
    use crate::test_support::opened::{Opened, open};

    #[gpui::test]
    fn dark_and_light_change_every_page_at_once(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let mut inks = Vec::new();
        for mode in [ThemeMode::Light, ThemeMode::Dark] {
            opened
                .window
                .update(|_, cx| Theme::app(cx).with_mode(mode).install(cx));
            opened.change(|view, window, cx| view.follow_look(window, cx));
            let ink = opened
                .window
                .update(|window, cx| Theme::of(window, cx).palette(Surface::Window).foreground());
            inks.push(ink.l);
        }
        assert!(
            inks[0] < inks[1],
            "dark ink on light, light ink on dark: {inks:?}"
        );
    }

    fn colored(
        count: usize,
        strength: f64,
    ) -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        let mut presets = gradient::pages().iter().flatten();
        while theme.color_count() < count {
            let preset = presets.next().expect("a preset of so many colors");
            theme.field_mut().apply(preset);
        }
        while theme.color_count() > count {
            theme.field_mut().remove_last();
        }
        theme.set_opacity(strength);
        theme
    }

    fn grounds(opened: &mut Opened) -> Vec<Hsla> {
        opened.window.update(|window, _| {
            let whole = window.viewport_size().scale(window.scale_factor());
            let quads = window.painted_quads().into_iter();
            let whole = quads.filter(|quad| quad.bounds.size == whole);
            whole
                .filter_map(|quad| quad.background.as_solid())
                .collect()
        })
    }

    fn images(opened: &mut Opened) -> usize {
        opened
            .window
            .update(|window, _| window.rendered_scene().polychrome_sprites.len())
    }

    fn worn(
        opened: &mut Opened,
        (mode, theme): (ThemeMode, &SpaceTheme),
    ) -> (Vec<Hsla>, usize) {
        opened
            .window
            .update(|_, cx| Theme::app(cx).with_mode(mode).install(cx));
        opened.change(|view, window, cx| view.wear(theme.clone(), window, cx));
        (grounds(opened), images(opened))
    }

    fn near(
        found: f32,
        want: f32,
    ) -> bool {
        (found - want).abs() < 0.002
    }

    #[gpui::test]
    fn a_page_shows_the_colors_of_its_space_under_a_light_veil(cx: &mut TestAppContext) {
        const LIGHT: (ThemeMode, [f32; 3]) = (ThemeMode::Light, [0.72, 0.18, 0.98]);
        const DARK: (ThemeMode, [f32; 3]) = (ThemeMode::Dark, [0.66, 0.24, 0.11]);
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let cases = [LIGHT, DARK].into_iter().flat_map(|look| {
            let strengths = [(0.25, 0.0), (0.525, 0.5), (0.8, 1.0)];
            (1..=3).flat_map(move |count| strengths.map(|strength| (look, count, strength)))
        });
        for ((mode, [floor, rise, paper]), count, (strength, s)) in cases {
            let theme = colored(count, strength);
            let (grounds, images) = worn(&mut opened, (mode, &theme));
            let veil = grounds.last().copied().unwrap_or_default();
            let case = format!("{mode:?} {count} {strength}: {grounds:?}");
            assert!(near(veil.a, rise.mul_add(s * s, floor)), "{case}");
            assert!((veil.l - paper).abs() < 0.01, "{case}");
            let is_image = count > 1;
            assert_eq!(images > 0, is_image, "{case}");
            let solid = grounds
                .iter()
                .rev()
                .nth(1)
                .is_some_and(|ground| ground.s > 0.01);
            assert!(solid || is_image, "{case}");
        }
    }

    #[gpui::test]
    fn the_code_has_the_desktop_s_ground_in_every_space(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        let modes = [ThemeMode::Light, ThemeMode::Dark].into_iter();
        for (mode, count) in modes.flat_map(|mode| [1, 3].map(|count| (mode, count))) {
            let (grounds, _) = worn(&mut opened, (mode, &colored(count, 0.8)));
            let plain = Theme::default().with_mode(mode).palette(Surface::Window);
            let found = grounds.last();
            assert_eq!(found, Some(&plain.pane_background()), "{mode:?} {count}");
        }
    }

    #[gpui::test]
    fn a_page_of_a_space_without_a_theme_is_plain_paper(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        for mode in [ThemeMode::Light, ThemeMode::Dark] {
            let (grounds, images) = worn(&mut opened, (mode, &SpaceTheme::default()));
            let plain = Theme::default().with_mode(mode).palette(Surface::Window);
            assert_eq!(grounds.last(), Some(&plain.pane_chrome_bg()), "{mode:?}");
            assert_eq!(images, 0, "{mode:?}");
        }
    }

    fn between(
        opened: &mut Opened,
        (ends, come): ([&SpaceTheme; 2], f32),
    ) -> f32 {
        let blend = Some((ends.map(SpaceTheme::clone), come));
        opened.change(|view, window, cx| view.blend(blend, window, cx));
        grounds(opened).last().map_or_default(|veil| veil.a)
    }

    #[gpui::test]
    fn it_says_which_grounds_it_wears_and_how_far_the_second_has_come(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let (plain, strong) = (SpaceTheme::default(), colored(1, 0.25));
        let ends = [plain.clone(), strong.clone()];
        opened.change(|view, window, cx| view.blend(Some((ends, 0.25)), window, cx));
        opened.change(|view, _, _| {
            assert_eq!(view.worn(), (&plain, Some(&strong)));
            assert!((view.come() - 0.25).abs() < f32::EPSILON);
        });
        opened.change(|view, window, cx| view.blend(None, window, cx));
        opened.change(|view, _, _| assert_eq!((view.worn().1, view.come()), (None, 0.0)));
    }

    #[gpui::test]
    fn the_veil_goes_over_from_one_space_to_the_other(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        let (plain, strong) = (SpaceTheme::default(), colored(1, 0.25));
        for (worn, ends) in [(&plain, [&plain, &strong]), (&strong, [&plain, &strong])] {
            opened.change(|view, window, cx| view.wear(worn.clone(), window, cx));
            let rest = grounds(&mut opened);
            let found = [0.25, 0.75].map(|come| between(&mut opened, (ends, come)));
            let is_between = near(found[0], 0.93) && near(found[1], 0.79);
            assert!(is_between, "{found:?}");
            opened.change(|view, window, cx| view.blend(None, window, cx));
            assert_eq!(grounds(&mut opened), rest);
        }
    }
}
