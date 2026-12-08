use gpui::Context;
use layout::{Command, Tab, TabId};

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(super) fn closable_beside(
        &self,
        kept: TabId,
        cx: &Context<'_, Self>,
    ) -> Vec<TabId> {
        let layout = self.state.layout();
        let unpinned = |id: &TabId| layout.tab(*id).is_some_and(|tab| !tab.is_pinned());
        let listed = self.tabs.read(cx).listed();
        listed.filter(|id| *id != kept).filter(unpinned).collect()
    }

    pub(super) fn close_others(
        &mut self,
        kept: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        let others = self.closable_beside(kept, cx);
        let shown = self.state.docked_showing().map(Tab::id);
        let follow = shown.filter(|shown| others.contains(shown));
        let mut commands: Vec<Command> = others
            .into_iter()
            .map(|tab| Command::CloseTab { tab })
            .collect();
        commands.extend(follow.map(|_| Command::ActivateTab { tab: kept }));
        self.apply_from_strip(&commands, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::super::tests::{menus, open_chats, order, pick, shown};
    use crate::shell::shell_view::test_support::{OTHER, list_tabs, listed, switch_to};
    use crate::shell::shell_view::tests::open_started_shell;

    #[gpui::test]
    fn close_closes_a_pinned_tab_and_close_others_leaves_pinned_ones(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2", "t3"]);
        pick(&mut opened, &menus, (0, "Pin Tab"));
        pick(&mut opened, &menus, (1, "Close Others"));
        assert_eq!(order(&opened), ["t1", "t2"]);
        assert_eq!(
            shown(&opened).as_deref(),
            Some("t2"),
            "the kept tab is shown"
        );
        pick(&mut opened, &menus, (0, "Close"));
        assert_eq!(order(&opened), ["t2"]);
    }

    #[gpui::test]
    fn close_others_stays_within_the_listed_tabs(cx: &mut TestAppContext) {
        for (scope, left) in [("project", vec!["t1", "far"]), ("all", vec!["t1"])] {
            let menus = menus(cx);
            let mut opened = listed(cx);
            opened.space.know(("far", OTHER));
            open_chats(&mut opened, &["far"]);
            switch_to(&mut opened, crate::shell::shell_view::tests::SPACE);
            open_chats(&mut opened, &["t2"]);
            list_tabs(&mut opened, scope);
            pick(&mut opened, &menus, (0, "Close Others"));
            assert_eq!(order(&opened), left, "{scope}");
        }
    }
}
