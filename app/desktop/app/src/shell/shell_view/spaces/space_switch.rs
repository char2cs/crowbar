use gpui::Context;
use layout::Tab;

use crate::panes::ide::tab_scope::TabScope;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn separate_per_space(&mut self) -> bool {
        self.tab_scope() == TabScope::Project && self.state.separate_spaces()
    }

    pub(crate) fn show_active_space(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.apply_space_theme(cx);
        let composer = self.seat_composer();
        let shown = self.state.showing().map(Tab::id);
        if shown == self.layout.read(cx).shown_tab() && composer == self.pane_area.composer {
            self.push_tabs(cx);
            return;
        }
        self.refresh(cx);
    }
}

#[cfg(test)]
mod tests {
    use layout::TabId;

    use super::*;
    use crate::shell::shell_view::assembly::tab_strip::TAB_LIST_SCOPE;
    use crate::shell::shell_view::tests::{Opened, SPACE, open_shell};

    fn shown(opened: &mut Opened) -> (Option<TabId>, bool) {
        opened.shell.read_with(&opened.window, |shell, cx| {
            let tab = shell.layout.read(cx).shown_tab();
            (tab, shell.tabs.read(cx).has_tabs())
        })
    }

    fn switch_to(
        opened: &mut Opened,
        space: &str,
    ) {
        opened.space.select(space);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, ShellView::on_data_changed);
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn switching_space_shows_that_space_s_tab_or_its_empty_stage(cx: &mut gpui::TestAppContext) {
        let mut opened = open_shell(cx);
        let (first, listed) = shown(&mut opened);
        assert!(first.is_some() && listed, "p1 shows its chat");
        switch_to(&mut opened, "p2");
        assert_eq!(
            shown(&mut opened),
            (None, false),
            "p2: the stage, no strip tab"
        );
        switch_to(&mut opened, SPACE);
        assert_eq!(shown(&mut opened), (first, true), "p1 again");
    }

    fn spaces_held(shell: &ShellView) -> Vec<String> {
        let tabs = shell.state.layout().tabs().iter();
        let mut spaces: Vec<String> = tabs.map(|tab| tab.space().to_owned()).collect();
        spaces.sort();
        spaces
    }

    #[gpui::test]
    fn a_mixed_tab_comes_apart_once_tabs_are_listed_per_space(cx: &mut gpui::TestAppContext) {
        let cases = [("all", vec!["p1"]), ("project", vec!["p1", "p2"])];
        for (scope, expected) in cases {
            let mut opened = open_shell(&mut *cx);
            opened.space.know(("t1", "p1"));
            opened.space.know(("t2", "p2"));
            let backend = opened
                .shell
                .read_with(&opened.window, |shell, _| shell.settings_backend());
            let backend = backend.expect("the settings");
            let key = settings::Key::new(TAB_LIST_SCOPE);
            let all = settings::Value::Text("all".into());
            settings::Write::set(&backend, &key, all).unwrap();
            opened.shell.update(&mut opened.window, |shell, cx| {
                crate::test_support::open_chat_beside(&mut shell.state, "t2");
                shell.refresh(cx);
            });
            let value = settings::Value::Text(scope.into());
            settings::Write::set(&backend, &key, value).unwrap();
            opened
                .shell
                .update(&mut opened.window, ShellView::apply_appearance);
            let held = opened
                .shell
                .read_with(&opened.window, |shell, _| spaces_held(shell));
            assert_eq!(held, expected, "{scope}");
        }
    }

    #[gpui::test]
    fn a_restored_mixed_tab_comes_apart_once_its_chats_are_known(cx: &mut gpui::TestAppContext) {
        let mut opened = open_shell(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            crate::test_support::open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        opened.space.know(("t1", "p1"));
        opened.space.know(("t2", "p2"));
        opened
            .shell
            .update(&mut opened.window, ShellView::on_data_changed);
        let held = opened
            .shell
            .read_with(&opened.window, |shell, _| spaces_held(shell));
        assert_eq!(held, ["p1", "p2"]);
    }
}
