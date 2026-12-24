use gpui::Context;
use gradient::SpaceTheme;
use layout::TabId;
use ui::{SpaceLook, Theme};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::spaces::theme::space_theme::tinting::{
    beside, ground_of, solved,
};

impl ShellView {
    pub(crate) fn dress_pips(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let floating: Vec<TabId> = self.pane_area.pips.0.keys().copied().collect();
        for tab in floating {
            self.dress_pip(tab, cx);
        }
    }

    pub(crate) fn dress_pip(
        &mut self,
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(space) = self
            .state
            .layout()
            .tab(tab)
            .map(|held| held.space().to_owned())
        else {
            return;
        };
        let theme = self.space_theme_of(&space);
        let Some(pip) = self.pane_area.pips.0.get_mut(&tab) else {
            return;
        };
        pip.wear_chrome(cx);
        let current = Theme::in_window(pip.id(), cx);
        let conditions = beside(&current, &pip.sidebar.read(cx).preferences());
        let look = SpaceLook::new(solved(&theme, conditions));
        pip.ground = Some(ground_of(&theme, conditions));
        let restyled = current.wearing(look) != current;
        if restyled {
            Theme::wear(pip.id(), look, cx);
        }
        pip.backdrop
            .update(cx, |backdrop, cx| backdrop.show(&theme, conditions, cx));
        if restyled {
            self.sync(cx);
        }
    }

    fn space_theme_of(
        &self,
        space: &str,
    ) -> SpaceTheme {
        let stored = self
            .settings_backend()
            .and_then(|settings| store::stored_theme(&settings, Some(space)));
        stored.map_or_else(SpaceTheme::default, |stored| stored.read())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::{Appearance, SpaceLook, SpaceTint, Theme};

    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};

    #[gpui::test]
    fn a_floating_window_wears_the_theme_of_its_tabs_space(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let id = pip.update(|window, _| window.window_handle().window_id());
        let (worn, main) = opened.window.update(|window, cx| {
            let main = Theme::in_window(window.window_handle().window_id(), cx);
            (Theme::in_window(id, cx), main)
        });
        assert_eq!(worn, main, "the same space, the same look");
    }

    #[gpui::test]
    fn a_floating_window_dressed_again_wears_its_spaces_theme_whatever_it_wore_meanwhile(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let id = pip.update(|window, _| window.window_handle().window_id());
        let worn = |opened: &mut crate::shell::shell_view::test_support::Opened| {
            opened.window.update(|_, cx| Theme::in_window(id, cx))
        };
        let dressed = worn(&mut opened);
        let other = SpaceLook::new(SpaceTint::of(gpui::rgb(0x00ff_0000), Appearance::Dark));
        opened.window.update(|_, cx| Theme::wear(id, other, cx));
        assert_ne!(worn(&mut opened), dressed, "worn something else");
        opened
            .shell
            .update(&mut opened.window, |shell, cx| shell.dress_pip(tab, cx));
        assert_eq!(worn(&mut opened), dressed, "its space's again");
    }
}
