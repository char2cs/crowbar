use gpui::{App, Context};
use gradient::SpaceTheme;
use layout::TabId;
use ui::{SpaceLook, Theme};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::spaces::theme::space_theme::tinting::beside;
use backdrop::{ground_of, solved};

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
        let theme = self.space_theme_of(&space, cx);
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
        cx: &App,
    ) -> SpaceTheme {
        let dragged = self
            .popover_picker(Some(space))
            .and_then(|picker| picker.read(cx).unsaved().cloned());
        if let Some(theme) = dragged {
            return theme;
        }
        self.stored_theme(space).read()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};
    use ui::{Appearance, SpaceLook, SpaceTint, Theme};

    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::{OTHER, SPACE, switch_to};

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
    fn a_floating_window_previews_the_theme_being_dragged(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let id = pip.update(|window, _| window.window_handle().window_id());
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE]);
        });
        opened.window.run_until_parked();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.toggle_theme_popover(window, cx);
        });
        opened.window.run_until_parked();
        let hint = opened.window.debug_bounds("theme-hint").expect("an editor");
        opened
            .window
            .simulate_click(hint.center(), Modifiers::none());
        let from = opened.window.debug_bounds("theme-primary").expect("a dot");
        let to = from.center() - point(px(100.0), px(0.0));
        let saved = opened.window.update(|_, cx| Theme::in_window(id, cx));
        let button = MouseButton::Left;
        opened
            .window
            .simulate_mouse_down(from.center(), button, Modifiers::none());
        opened
            .window
            .simulate_mouse_move(to, button, Modifiers::none());
        opened.window.run_until_parked();
        let (dragged, main) = opened.window.update(|window, cx| {
            let main = Theme::in_window(window.window_handle().window_id(), cx);
            (Theme::in_window(id, cx), main)
        });
        assert_ne!(dragged, saved, "previewed before the release");
        assert_eq!(dragged, main, "as the main window shows it");
    }

    #[gpui::test]
    fn a_floating_window_follows_its_space_s_theme_while_the_main_one_shows_another(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let id = pip.update(|window, _| window.window_handle().window_id());
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE, OTHER]);
        });
        switch_to(&mut opened, OTHER);
        let plain = opened.window.update(|_, cx| Theme::in_window(id, cx));
        let mut theme = gradient::SpaceTheme::default();
        theme.field_mut().place(gradient::Point::new(300.0, 171.0));
        let text = store::theme_text(&theme).expect("a text");
        shell.update(&mut opened.window, |shell, _| {
            shell.data.paint_project(SPACE, &text);
        });
        opened.window.run_until_parked();
        let worn = opened.window.update(|_, cx| Theme::in_window(id, cx));
        assert_ne!(worn, plain, "coloured from elsewhere");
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
