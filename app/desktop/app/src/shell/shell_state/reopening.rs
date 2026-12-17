use layout::{Command, SpaceId, Tab, TabId};
use protocol::{PaneId, PaneTypeId, Params};

use crate::panes::ide::closed_item::ClosedItem;
use crate::panes::ide::closed_tab::ClosedTab;
use crate::panes::ide::known_chats::KnownChats;
use crate::panes::kinds::core_panes::THREAD_ID;
use crate::panes::terminals::terminal_ids::without_session;
use crate::shell::shell_state::ShellState;

mod reopened;
pub(crate) use reopened::Reopened;

impl ShellState {
    pub(crate) fn reopenable(&self) -> bool {
        let (layout, active) = (self.history.layout(), self.space.active());
        let known = (self.space.as_ref() as &dyn KnownChats, active.as_str());
        self.closed.offers(|item| item.restorable(layout, known))
    }

    pub(crate) fn reopen_closed(&mut self) -> Reopened {
        let (layout, active) = (self.history.layout(), self.space.active());
        let known = (self.space.as_ref() as &dyn KnownChats, active.as_str());
        let newest = self
            .closed
            .take_newest(|item| item.restorable(layout, known));
        match newest {
            None => Reopened::Nothing,
            Some(ClosedItem::Pane(spec)) => {
                self.open_spec(spec);
                Reopened::Pane
            },
            Some(ClosedItem::View(closed)) => Reopened::View(self.restore(closed)),
        }
    }

    pub(super) fn reopen_chat(
        &mut self,
        (type_id, params): (&PaneTypeId, &Params),
    ) -> bool {
        let Some(chat) = params.get(THREAD_ID).filter(|_| type_id.is_chat()) else {
            return false;
        };
        let (layout, active) = (self.history.layout(), self.space.active());
        let known = (self.space.as_ref() as &dyn KnownChats, active.as_str());
        let newest = self.closed.take_newest(|item| match item {
            ClosedItem::View(closed) => {
                let kept = closed.restorable(layout, known);
                kept.filter(|kept| kept.chats().iter().any(|held| held == chat))
            },
            ClosedItem::Pane(_) => None,
        });
        newest.map(|closed| self.restore(closed)).is_some()
    }

    pub(crate) fn reopen_closed_pane(&mut self) -> bool {
        let layout = self.history.layout();
        let newest = self.closed.take_newest(|item| item.hosted_pane(layout));
        let Some(spec) = newest else {
            return false;
        };
        self.open_spec(spec);
        true
    }

    pub(crate) fn forget_closed_in(
        &mut self,
        spaces: &[String],
    ) {
        self.closed.forget_chatless_in(spaces);
        self.save();
    }

    fn restore(
        &mut self,
        ClosedTab { tab }: ClosedTab,
    ) -> TabId {
        let id = tab.id();
        let restore = Command::RestoreTab {
            tab: Box::new(tab.clone()),
        };
        let adoption = self.survivor_s_space(&tab);
        let activate = Command::ActivateTab { tab: id };
        let panes = tab.pane_ids().into_iter();
        let fresh_shells = panes.filter_map(|pane| fresh_shell(&tab, pane));
        let commands = std::iter::once(restore)
            .chain(adoption)
            .chain(std::iter::once(activate))
            .chain(fresh_shells)
            .collect();
        self.apply(commands);
        self.closed.forget_panes_in(&tab);
        self.save();
        id
    }

    fn survivor_s_space(
        &self,
        tab: &Tab,
    ) -> Option<Command> {
        let panes = tab.pane_ids();
        let chats = panes.iter().filter_map(|pane| tab.pane(pane));
        let chats = chats.filter(|held| held.type_id.is_chat());
        let spaces: Vec<String> = chats
            .filter_map(|held| self.space.of_chat(held.params.get(THREAD_ID)?))
            .collect();
        let heir = spaces.first()?;
        let stranded = !spaces.iter().any(|space| space == tab.space());
        stranded.then(|| Command::AdoptSpace {
            tab: tab.id(),
            space: SpaceId::new(heir.clone()),
        })
    }
}

fn fresh_shell(
    tab: &Tab,
    pane: PaneId,
) -> Option<Command> {
    let state = without_session(tab.pane(&pane)?)?;
    Some(Command::SetPaneState { pane, state })
}

#[cfg(test)]
mod tests {
    use layout::PaneInstance;
    use protocol::PaneState;

    use super::*;
    use crate::panes::kinds::core_panes::{TERMINAL, chat_params, chat_type};
    use crate::panes::kinds::pane_spec::PaneSpec;
    use crate::test_support::{ShellRig, open_chat, open_chat_beside, restarted, shell_rig};

    fn held(
        rig: &ShellRig,
        spec: &PaneSpec,
    ) -> Option<PaneId> {
        let found = rig.shell.layout().find_pane(&spec.type_id, &spec.params);
        found.map(|pane| pane.pane_id.clone())
    }

    fn chat(
        rig: &ShellRig,
        thread: &str,
    ) -> Option<PaneId> {
        let params = chat_params(thread).unwrap();
        let found = rig.shell.layout().find_pane(&chat_type().unwrap(), &params);
        found.map(|pane| pane.pane_id.clone())
    }

    fn close(
        rig: &mut ShellRig,
        pane: PaneId,
    ) {
        rig.shell.apply(vec![Command::ClosePane { pane }]);
    }

    fn close_tab_of(
        rig: &mut ShellRig,
        thread: &str,
    ) {
        let pane = chat(rig, thread).unwrap();
        let tab = rig.shell.layout().tab_of(&pane).unwrap().id();
        rig.shell.apply(vec![Command::CloseTab { tab }]);
    }

    fn views(rig: &ShellRig) -> Vec<String> {
        let tabs = rig.shell.layout().tabs().iter();
        let chats = tabs.map(|tab| {
            let panes = tab.pane_ids().into_iter();
            let chats = panes.filter_map(|pane| tab.pane(&pane)?.params.get(THREAD_ID));
            format!("{}:{}", tab.space(), chats.collect::<Vec<_>>().join("+"))
        });
        chats.collect()
    }

    #[test]
    fn nothing_closed_offers_nothing() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        assert!(!rig.shell.reopenable());
        assert_eq!(rig.shell.reopen_closed(), Reopened::Nothing);
        assert!(!rig.shell.reopen_closed_pane());
    }

    #[test]
    fn the_ide_reopens_a_closed_file_tab_once_and_never_the_chat() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        rig.shell
            .open_spec(PaneSpec::editor("t1", "src/a.ts").unwrap());
        let file = rig.shell.layout().tabs()[0].pane_ids()[1].clone();
        let host = chat(&rig, "t1").unwrap();
        close(&mut rig, file);
        close(&mut rig, host);
        assert!(!rig.shell.reopen_closed_pane(), "nowhere to put the file");
        open_chat(&mut rig.shell, "t1");
        assert!(rig.shell.reopen_closed_pane(), "the file is reopened");
        assert!(
            !rig.shell.reopen_closed_pane(),
            "only once, and not the chat"
        );
        assert_eq!(rig.shell.layout().pane_count(), 2, "the chat and its file");
    }

    #[test]
    fn the_ide_skips_a_file_whose_chat_is_not_open() {
        let mut rig = shell_rig();
        let editors = ["t1", "t2"].map(|thread| {
            open_chat(&mut rig.shell, thread);
            let spec = PaneSpec::editor(thread, "src/a.ts").unwrap();
            rig.shell.open_spec(spec.clone());
            spec
        });
        for spec in &editors {
            let pane = held(&rig, spec).unwrap();
            close(&mut rig, pane);
        }
        let pane = chat(&rig, "t2").unwrap();
        close(&mut rig, pane);
        assert!(
            rig.shell.reopen_closed_pane(),
            "the older file has its chat"
        );
        assert!(held(&rig, &editors[0]).is_some(), "t1's file is back");
        assert!(!rig.shell.reopen_closed_pane(), "t2 is not open");
        open_chat(&mut rig.shell, "t2");
        assert!(rig.shell.reopen_closed_pane(), "still remembered");
        assert!(held(&rig, &editors[1]).is_some(), "t2's file is back");
    }

    #[test]
    fn tabs_and_files_come_back_newest_first() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        open_chat(&mut rig.shell, "t2");
        let spec = PaneSpec::editor("t1", "src/a.ts").unwrap();
        rig.shell.open_spec(spec.clone());
        close_tab_of(&mut rig, "t2");
        let file = held(&rig, &spec).unwrap();
        close(&mut rig, file);
        assert_eq!(rig.shell.reopen_closed(), Reopened::Pane);
        assert!(held(&rig, &spec).is_some() && chat(&rig, "t2").is_none());
        assert!(matches!(rig.shell.reopen_closed(), Reopened::View(_)));
        assert!(chat(&rig, "t2").is_some());
        assert_eq!(rig.shell.reopen_closed(), Reopened::Nothing);
    }

    #[test]
    fn a_tab_brings_its_files_back_once() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        rig.shell
            .open_spec(PaneSpec::editor("t1", "src/a.ts").unwrap());
        let before = rig.shell.layout().tabs().to_vec();
        close_tab_of(&mut rig, "t1");
        assert!(matches!(rig.shell.reopen_closed(), Reopened::View(_)));
        assert_eq!(rig.shell.layout().tabs(), before, "with its file");
        assert!(!rig.shell.reopenable(), "the file is not offered again");
    }

    type Gone = (&'static str, fn(&mut ShellRig), &'static [&'static str]);

    const SKIPPED_CASES: [Gone; 2] = [
        ("deleted", |rig| rig.space.delete("t2"), &[":t1"]),
        (
            "open elsewhere",
            |rig| open_chat(&mut rig.shell, "t2"),
            &[":t2", ":t1"],
        ),
    ];

    #[test]
    fn a_tab_that_cannot_return_is_passed_over_for_the_one_closed_before_it() {
        for (name, change, expected) in SKIPPED_CASES {
            let mut rig = shell_rig();
            open_chat(&mut rig.shell, "t1");
            open_chat(&mut rig.shell, "t2");
            close_tab_of(&mut rig, "t1");
            close_tab_of(&mut rig, "t2");
            change(&mut rig);
            assert!(matches!(rig.shell.reopen_closed(), Reopened::View(_)));
            let mut open = views(&rig);
            open.sort_by(|a, b| b.cmp(a));
            assert_eq!(open, expected, "{name}");
            assert_eq!(rig.shell.reopen_closed(), Reopened::Nothing, "{name}");
        }
    }

    #[test]
    fn a_tab_whose_own_space_s_chat_was_deleted_returns_to_the_survivor_s_space() {
        let mut rig = shell_rig();
        rig.space.select("p1");
        rig.space.know(("t1", "p1"));
        rig.space.know(("t2", "p2"));
        open_chat(&mut rig.shell, "t1");
        open_chat_beside(&mut rig.shell, "t2");
        close_tab_of(&mut rig, "t1");
        rig.space.delete("t1");
        let Reopened::View(tab) = rig.shell.reopen_closed() else {
            panic!("the survivor's tab");
        };
        assert_eq!(views(&rig), ["p2:t2"]);
        let shown = rig.shell.layout().showing("p2").map(Tab::id);
        assert_eq!(shown, Some(tab), "and is that space's tab");
    }

    #[test]
    fn a_departed_space_s_settings_tab_is_forgotten() {
        let mut rig = shell_rig();
        rig.space.select("p1");
        rig.shell.open_settings();
        let tab = rig.shell.layout().tabs()[0].id();
        rig.shell.apply(vec![Command::CloseTab { tab }]);
        assert!(rig.shell.reopenable(), "settings is a tab like another");
        rig.shell.forget_closed_in(&["p1".to_owned()]);
        assert!(!rig.shell.reopenable());
    }

    #[test]
    fn a_reopened_terminal_starts_a_shell_of_its_own() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        let spec = PaneSpec::terminal("x", "t1", Some("/work/src")).unwrap();
        rig.shell.open_spec(spec.clone());
        let pane = held(&rig, &spec).unwrap();
        let saved = serde_json::json!({ "directory": "/work/src", "sessionId": "s1" });
        let state = PaneState::new(saved).unwrap();
        rig.shell.apply(vec![Command::SetPaneState {
            pane: pane.clone(),
            state,
        }]);
        close_tab_of(&mut rig, "t1");
        rig.shell.reopen_closed();
        let found: Option<&PaneInstance> = rig.shell.layout().pane(&pane);
        let found = found.filter(|found| found.type_id.as_str() == TERMINAL);
        let state = found.map(|found| found.state.as_value().clone());
        assert_eq!(state, Some(serde_json::json!({ "directory": "/work/src" })));
        assert_eq!(rig.shell.terminals().saved_session(&pane), None);
    }

    fn set_state(
        rig: &mut ShellRig,
        pane: &PaneId,
        state: serde_json::Value,
    ) {
        let pane = pane.clone();
        let state = PaneState::new(state).unwrap();
        rig.shell.apply(vec![Command::SetPaneState { pane, state }]);
    }

    fn lived_tabs() -> [(PaneSpec, serde_json::Value, serde_json::Value); 3] {
        let shell = serde_json::json!({ "directory": "/work/src", "name": "Terminal 1", "sessionId": "s1" });
        let fresh = serde_json::json!({ "directory": "/work/src", "name": "Terminal 1" });
        let page = serde_json::json!({ "url": "http://a.test/" });
        let review = serde_json::json!({ "reveal": "src/a.ts" });
        [
            (
                PaneSpec::terminal("x", "t1", Some("/work/src")).unwrap(),
                shell,
                fresh,
            ),
            (
                PaneSpec::agent_browser("b9", "t1", Some("http://a.test/")).unwrap(),
                page.clone(),
                page,
            ),
            (
                PaneSpec::review("t1", Some("src/a.ts")).unwrap(),
                review.clone(),
                review,
            ),
        ]
    }

    #[test]
    fn a_closed_ide_tab_of_any_kind_comes_back_as_it_was_but_with_a_fresh_shell() {
        for (spec, lived, expected) in lived_tabs() {
            let mut rig = shell_rig();
            open_chat(&mut rig.shell, "t1");
            rig.shell.open_spec(spec.clone());
            let pane = held(&rig, &spec).unwrap();
            set_state(&mut rig, &pane, lived);
            close(&mut rig, pane);
            assert_eq!(rig.shell.reopen_closed(), Reopened::Pane, "{spec:?}");
            let back = held(&rig, &spec).and_then(|pane| rig.shell.layout().pane(&pane).cloned());
            let state = back.map(|pane| pane.state.as_value().clone());
            assert_eq!(state, Some(expected), "{spec:?}");
        }
    }

    #[test]
    fn a_closed_tab_that_is_open_again_is_not_offered() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        let review = PaneSpec::review("t1", None).unwrap();
        rig.shell.open_spec(review.clone());
        let pane = held(&rig, &review).unwrap();
        close(&mut rig, pane);
        rig.shell.open_spec(review);
        assert!(!rig.shell.reopenable());
        assert_eq!(rig.shell.reopen_closed(), Reopened::Nothing);
    }

    #[test]
    fn closed_tabs_and_files_come_back_newest_first_after_a_restart() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        open_chat(&mut rig.shell, "t2");
        let spec = PaneSpec::editor("t1", "src/a.ts").unwrap();
        rig.shell.open_spec(spec.clone());
        close_tab_of(&mut rig, "t2");
        let file = held(&rig, &spec).unwrap();
        close(&mut rig, file);
        let mut rig = restarted(rig);
        assert!(rig.shell.reopenable());
        assert_eq!(rig.shell.reopen_closed(), Reopened::Pane);
        assert!(held(&rig, &spec).is_some() && chat(&rig, "t2").is_none());
        let mut rig = restarted(rig);
        assert!(matches!(rig.shell.reopen_closed(), Reopened::View(_)));
        assert!(chat(&rig, "t2").is_some());
        let rig = restarted(rig);
        assert!(!rig.shell.reopenable(), "what came back is forgotten");
    }

    #[test]
    fn the_ide_s_reopened_file_and_a_departed_space_stay_forgotten_after_a_restart() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        let spec = PaneSpec::editor("t1", "src/a.ts").unwrap();
        rig.shell.open_spec(spec.clone());
        let file = held(&rig, &spec).unwrap();
        close(&mut rig, file);
        let mut rig = restarted(rig);
        assert!(rig.shell.reopen_closed_pane());
        let mut rig = restarted(rig);
        assert!(!rig.shell.reopenable(), "the file");
        rig.space.select("p1");
        rig.shell.open_settings();
        let tab = rig.shell.layout().showing("p1").unwrap().id();
        rig.shell.apply(vec![Command::CloseTab { tab }]);
        rig.shell.forget_closed_in(&["p1".to_owned()]);
        assert!(
            !restarted(rig).shell.reopenable(),
            "the departed space's tab"
        );
    }

    #[test]
    fn a_pane_opened_after_a_restart_never_takes_a_closed_tab_s_ids() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        open_chat(&mut rig.shell, "t2");
        close_tab_of(&mut rig, "t2");
        let mut rig = restarted(rig);
        open_chat(&mut rig.shell, "t3");
        assert!(matches!(rig.shell.reopen_closed(), Reopened::View(_)));
        assert!(chat(&rig, "t2").is_some() && chat(&rig, "t3").is_some());
        assert_eq!(rig.shell.layout().tabs().len(), 3);
    }

    #[test]
    fn a_tab_reopened_after_a_restart_keeps_its_address_and_gets_a_fresh_shell() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        let terminal = PaneSpec::terminal("x", "t1", Some("/work/src")).unwrap();
        rig.shell.open_spec(terminal.clone());
        let shell_pane = held(&rig, &terminal).unwrap();
        let saved = serde_json::json!({ "directory": "/work/src", "sessionId": "s1" });
        rig.shell.apply(vec![Command::SetPaneState {
            pane: shell_pane.clone(),
            state: PaneState::new(saved).unwrap(),
        }]);
        let browser = PaneSpec::agent_browser("b9", "t1", Some("http://a.test/")).unwrap();
        rig.shell.open_spec(browser.clone());
        let page = held(&rig, &browser).unwrap();
        close_tab_of(&mut rig, "t1");
        let mut rig = restarted(rig);
        rig.shell.reopen_closed();
        let state = |pane: &PaneId| {
            let found = rig.shell.layout().pane(pane);
            found.map(|found| found.state.as_value().clone())
        };
        let fresh = serde_json::json!({ "directory": "/work/src" });
        assert_eq!(state(&shell_pane), Some(fresh));
        let address = serde_json::json!({ "url": "http://a.test/" });
        assert_eq!(state(&page), Some(address));
    }

    fn with_files(
        rig: &mut ShellRig,
        thread: &str,
        files: &[&str],
    ) {
        for file in files {
            let spec = PaneSpec::editor(thread, file).unwrap();
            rig.shell.open_spec(spec);
        }
    }

    fn open_row(
        rig: &mut ShellRig,
        thread: &str,
    ) {
        let row = (chat_type().unwrap(), chat_params(thread).unwrap());
        rig.shell.open_view(row.0, row.1);
    }

    fn middle_tab_with_files() -> ShellRig {
        let mut rig = shell_rig();
        for thread in ["t1", "t2", "t3"] {
            open_chat(&mut rig.shell, thread);
        }
        with_files(&mut rig, "t2", &["src/a.ts", "src/b.ts"]);
        let a = held(&rig, &PaneSpec::editor("t2", "src/a.ts").unwrap()).unwrap();
        rig.shell.apply(vec![Command::FocusPane { pane: a }]);
        rig
    }

    #[test]
    fn opening_a_closed_chat_again_brings_back_its_tab_at_the_end_of_the_strip() {
        type Between = fn(ShellRig) -> ShellRig;
        let cases: [(&str, Between); 2] = [("at once", |rig| rig), ("after a restart", restarted)];
        for (name, between) in cases {
            let mut rig = middle_tab_with_files();
            let mut expected = rig.shell.layout().tabs().to_vec();
            let reopened = expected.remove(1);
            expected.push(reopened);
            close_tab_of(&mut rig, "t2");
            let mut rig = between(rig);
            open_row(&mut rig, "t2");
            assert_eq!(rig.shell.layout().tabs(), expected, "{name}");
            assert!(!rig.shell.reopenable(), "{name}");
        }
    }

    #[test]
    fn a_chat_closed_twice_comes_back_as_it_was_last_closed() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        with_files(&mut rig, "t1", &["src/a.ts"]);
        close_tab_of(&mut rig, "t1");
        open_chat(&mut rig.shell, "t1");
        with_files(&mut rig, "t1", &["src/b.ts"]);
        let before = rig.shell.layout().tabs().to_vec();
        close_tab_of(&mut rig, "t1");
        assert_eq!(rig.shell.closed.tabs().count(), 1, "one per chat");
        open_row(&mut rig, "t1");
        assert_eq!(rig.shell.layout().tabs(), before);
    }
}
