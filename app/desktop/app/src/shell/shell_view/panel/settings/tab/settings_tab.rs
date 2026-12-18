use gpui::{Context, Window};
use settings::PageId;

use crate::panes::surface::content::source::disabled_view::settings_page;
use crate::shell::shell_view::ShellView;

const HOSTS_PAGE: &str = "hosts";

impl ShellView {
    pub(crate) fn show_settings(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_settings_page(None, window, cx);
    }

    pub(crate) fn show_hosts_page(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_settings_page(Some(PageId::from(HOSTS_PAGE)), window, cx);
    }

    pub(crate) fn show_extension_settings(
        &mut self,
        extension: &str,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let page = settings_page(extension);
        self.show_settings_page(Some(page), window, cx);
    }

    pub(crate) fn show_settings_page(
        &mut self,
        page: Option<PageId>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pane) = self.state.open_settings() else {
            return;
        };
        self.refresh(cx);
        let native = self.source.native();
        if let Some(page) = page {
            native.settings().show_page(&pane, page, cx);
        }
        native.focus(&pane, window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::PaneId;

    use crate::panes::surface::content::setting::settings_lookup::is_settings;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{OTHER, listed, switch_to, tabs_of};
    use crate::shell::shell_view::test_support::{Opened, SPACE, open_started_shell};

    fn show(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.show_settings(window, cx);
        });
        opened.window.run_until_parked();
    }

    fn settings_panes(shell: &ShellView) -> Vec<(String, PaneId)> {
        let layout = shell.state.layout();
        let held = layout.tabs().iter().flat_map(|tab| {
            let space = tab.space().to_owned();
            tab.pane_ids()
                .into_iter()
                .map(move |pane| (space.clone(), pane))
        });
        held.filter(|(_, pane)| is_settings(layout, pane)).collect()
    }

    fn spaces_with_settings(opened: &Opened) -> Vec<String> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let panes = settings_panes(shell);
            panes.into_iter().map(|(space, _)| space).collect()
        })
    }

    fn shown_space(opened: &Opened) -> String {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.space())
    }

    fn drawn(
        opened: &mut Opened,
        selector: &'static str,
    ) -> bool {
        opened.window.debug_bounds(selector).is_some()
    }

    fn typed(
        opened: &mut Opened,
        text: &str,
    ) {
        opened.window.simulate_input(text);
        opened.window.run_until_parked();
    }

    fn the_shell_holds_the_keyboard(opened: &mut Opened) -> bool {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, _| {
            shell.focus.is_focused(window)
        })
    }

    #[gpui::test]
    fn opening_settings_twice_keeps_one_tab_in_the_space(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let before = tabs_of(&opened, SPACE);
        show(&mut opened);
        show(&mut opened);
        assert_eq!(tabs_of(&opened, SPACE), before + 1);
        assert_eq!(spaces_with_settings(&opened), [SPACE]);
    }

    #[gpui::test]
    fn each_space_gets_its_own_settings_tab_and_opening_never_switches_space(
        cx: &mut TestAppContext
    ) {
        let mut opened = listed(cx);
        show(&mut opened);
        switch_to(&mut opened, OTHER);
        show(&mut opened);
        assert_eq!(shown_space(&opened), OTHER);
        assert_eq!(spaces_with_settings(&opened), [SPACE, OTHER]);
        switch_to(&mut opened, SPACE);
        show(&mut opened);
        assert_eq!(shown_space(&opened), SPACE);
        assert_eq!(spaces_with_settings(&opened), [SPACE, OTHER]);
    }

    fn spaces_become(
        opened: &mut Opened,
        space: &str,
    ) {
        opened.space.select(space);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, ShellView::on_data_changed);
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn settings_opens_with_no_space_and_the_next_space_takes_the_tab(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        spaces_become(&mut opened, "");
        show(&mut opened);
        show(&mut opened);
        assert!(drawn(&mut opened, "settings-view"));
        assert_eq!(spaces_with_settings(&opened), [""]);
        spaces_become(&mut opened, OTHER);
        assert_eq!(spaces_with_settings(&opened), [OTHER]);
        assert!(drawn(&mut opened, "settings-view"));
        show(&mut opened);
        assert_eq!(spaces_with_settings(&opened), [OTHER]);
    }

    #[gpui::test]
    fn a_space_with_its_own_settings_tab_closes_the_one_opened_with_no_space(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        show(&mut opened);
        spaces_become(&mut opened, "");
        show(&mut opened);
        assert_eq!(spaces_with_settings(&opened), [SPACE, ""]);
        spaces_become(&mut opened, SPACE);
        assert_eq!(spaces_with_settings(&opened), [SPACE]);
    }

    #[gpui::test]
    fn a_settings_tab_is_not_a_modal(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        show(&mut opened);
        let modal = opened
            .shell
            .read_with(&opened.window, ShellView::modal_open);
        assert!(!modal);
        assert!(drawn(&mut opened, "settings-view"));
    }

    #[gpui::test]
    fn the_host_settings_link_lands_on_hosts(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        show(&mut opened);
        typed(&mut opened, "font");
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let link = sidebar::Command::OpenHostSettings(sidebar::HostId::from("box"));
            shell.on_sidebar_command(&link, window, cx);
        });
        opened.window.run_until_parked();
        assert!(drawn(&mut opened, "settings-page-hosts"));
        assert_eq!(spaces_with_settings(&opened), [SPACE]);
    }

    #[gpui::test]
    fn the_search_takes_the_keyboard_with_the_tab(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let chats = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.showing().map(layout::Tab::id)
        });
        show(&mut opened);
        typed(&mut opened, "term");
        assert!(!drawn(&mut opened, "rail-appearance"), "the search took it");
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let tab = chats.expect("a chat tab");
            shell.apply_from_strip(&[layout::Command::ActivateTab { tab }], cx);
        });
        opened.window.run_until_parked();
        assert!(!drawn(&mut opened, "settings-view"), "the chat tab shows");
        assert!(the_shell_holds_the_keyboard(&mut opened));
        let settings = opened
            .shell
            .read_with(&opened.window, |shell, _| settings_panes(shell).remove(0).1);
        shell.update(&mut opened.window, |shell, cx| {
            let tab = shell.state.layout().tab_of(&settings).map(layout::Tab::id);
            let tab = tab.expect("the settings tab");
            shell.apply_from_strip(&[layout::Command::ActivateTab { tab }], cx);
        });
        opened.window.run_until_parked();
        typed(&mut opened, "inal");
        assert!(drawn(&mut opened, "rail-terminal"));
        assert!(!the_shell_holds_the_keyboard(&mut opened));
    }

    #[gpui::test]
    fn closing_the_settings_tab_gives_the_keyboard_back_to_the_shell(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        show(&mut opened);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let (_, pane) = settings_panes(shell).remove(0);
            shell.apply_guarded(vec![layout::Command::ClosePane { pane }], cx);
        });
        opened.window.run_until_parked();
        assert!(!drawn(&mut opened, "settings-view"));
        assert!(the_shell_holds_the_keyboard(&mut opened));
    }
}
