use layout::{Command, SpaceId, Tab};

use crate::panes::surface::content::setting::settings_lookup::{is_settings, settings_of};
use crate::panes::surface::kinds::core::core_panes::THREAD_ID;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn adopt_unowned(&mut self) {
        let unowned = self.history.layout().tabs().iter();
        let unowned = unowned.filter(|tab| tab.space().is_empty());
        let adoptions: Vec<Command> = unowned.filter_map(|tab| self.adoption(tab)).collect();
        if adoptions.is_empty() {
            return;
        }
        self.run(adoptions);
    }

    fn adoption(
        &self,
        tab: &Tab,
    ) -> Option<Command> {
        let chats: Vec<&str> = tab
            .pane_ids()
            .iter()
            .filter_map(|pane| tab.pane(pane)?.params.get(THREAD_ID))
            .collect();
        let known = chats.iter().find_map(|chat| self.space.of_chat(chat));
        let unsaved = tab.pane_ids().iter().any(|pane| self.dirty.contains(pane));
        let ownerless = chats.is_empty() || unsaved;
        let active = ownerless.then(|| self.space.active());
        let space = known.or(active).filter(|space| !space.is_empty())?;
        if self.doubles_settings(tab, &space) {
            return Some(Command::CloseTab { tab: tab.id() });
        }
        Some(Command::AdoptSpace {
            tab: tab.id(),
            space: SpaceId::new(space),
        })
    }

    fn doubles_settings(
        &self,
        tab: &Tab,
        space: &str,
    ) -> bool {
        let layout = self.history.layout();
        let panes = tab.pane_ids();
        let only_settings = panes.iter().all(|pane| is_settings(layout, pane));
        only_settings && settings_of(layout, space).is_some()
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::rc::Rc;
    use std::sync::Arc;

    use serde_json::json;
    use webview::MockPlatform;

    use super::*;
    use crate::system::test_support::{FakeSpace, LAYOUT_PATH, MemoryFiles, mock_host};

    fn leaf(
        chat: Option<&str>,
        tabs: &[&str],
    ) -> serde_json::Value {
        json!({"node": "leaf", "chat": chat, "tabs": tabs, "active": tabs.first(), "pinned": 0,
            "editorOpen": chat.is_none(), "chatSelected": chat.is_some()})
    }

    fn stored_tab(
        (id, pane): (u64, &str),
        (type_id, params): (&str, serde_json::Value),
    ) -> serde_json::Value {
        let chat = (type_id == "core.chat").then_some(pane);
        let tabs: Vec<&str> = chat.map_or_else(|| vec![pane], |_| Vec::new());
        let instance = json!({"paneId": pane, "type": type_id, "params": params, "state": null});
        json!({"id": id, "title": "", "panes": {pane: instance}, "tree": leaf(chat, &tabs),
            "focused": pane})
    }

    fn v3() -> String {
        let tabs = [
            stored_tab((1, "a"), ("core.chat", json!({"threadId": "c2"}))),
            stored_tab((2, "b"), ("core.settings", json!({}))),
            stored_tab((3, "c"), ("core.chat", json!({"threadId": "unknown"}))),
        ];
        json!({"version": 3, "active": 1, "tabs": tabs}).to_string()
    }

    fn spaces(shell: &ShellState) -> Vec<String> {
        shell
            .layout()
            .tabs()
            .iter()
            .map(|tab| tab.space().to_owned())
            .collect()
    }

    #[test]
    fn a_stored_tab_takes_its_chat_s_space_and_a_chatless_one_the_active_space() {
        let files = Arc::new(MemoryFiles::default());
        files.seed(Path::new(LAYOUT_PATH), &v3());
        let space = Rc::new(FakeSpace::default());
        space.select("p1");
        space.know(("c2", "p2"));
        let port = Rc::<FakeSpace>::clone(&space);
        let mock = Rc::new(MockPlatform::default());
        let mut shell = ShellState::new(mock_host(&mock), files.store(), port).unwrap();
        shell.adopt_unowned();
        assert_eq!(spaces(&shell), ["p2", "p1", ""], "the unknown chat waits");
        let shown = shell.layout().showing("p2").map(Tab::id);
        assert_eq!(shown, Some(layout::TabId(1)), "p2 shows the old active tab");
        space.know(("unknown", "p3"));
        shell.adopt_unowned();
        assert_eq!(spaces(&shell), ["p2", "p1", "p3"], "adopted once known");
    }

    #[test]
    fn unsaved_work_left_by_the_last_space_is_adopted_once_a_space_appears() {
        let files = Arc::new(MemoryFiles::default());
        files.seed(Path::new(LAYOUT_PATH), &v3());
        let space = Rc::new(FakeSpace::default());
        let port = Rc::<FakeSpace>::clone(&space);
        let mock = Rc::new(MockPlatform::default());
        let mut shell = ShellState::new(mock_host(&mock), files.store(), port).unwrap();
        let unsaved = shell.layout().tabs()[2].pane_ids()[0].clone();
        shell.mark_dirty(unsaved);
        shell.adopt_unowned();
        assert_eq!(spaces(&shell), ["", "", ""], "no space to take it yet");
        space.select("p9");
        shell.adopt_unowned();
        assert_eq!(spaces(&shell), ["", "p9", "p9"], "the unsaved one too");
    }
}
