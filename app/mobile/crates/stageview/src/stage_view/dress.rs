use gpui::{Context, Window};
use gradient::{Conditions, SpaceTheme};
use ui::{SpaceLook, Theme};

use crate::stage_view::StageView;
use crate::stage_view::filled::Filled;
use stage::Page;

impl StageView {
    pub fn wear(
        &mut self,
        theme: SpaceTheme,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.theme = theme;
        let conditions = backdrop::conditions_of(&Theme::app(cx));
        let look = SpaceLook::new(backdrop::solved(&self.theme, conditions));
        Theme::wear(window.window_handle().window_id(), look, cx);
        self.paint_the_grounds(conditions, cx);
        cx.notify();
    }

    pub fn blend(
        &mut self,
        blend: Option<([SpaceTheme; 2], f32)>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.blend != blend {
            self.blend = blend;
            self.paint_the_grounds(backdrop::conditions_of(&Theme::app(cx)), cx);
        }
    }

    fn paint_the_grounds(
        &self,
        conditions: Conditions,
        cx: &mut Context<'_, Self>,
    ) {
        let slots = self.slots.values().map(|slot| &slot.ground);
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
        let make = || Filled::empty(look, cx);
        self.slots.entry(page).or_insert_with(make)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use ui::{Surface, ThemeMode};

    use super::*;
    use crate::test_support::opened::open;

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
}
