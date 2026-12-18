use layout::{Layout, PaneInstance, Tab};
use protocol::PaneId;
use serde::{Deserialize, Serialize};

use crate::panes::strip::ide::closed::known_chats::KnownChats;
use crate::panes::strip::tracking::focus::focused_chat::chat_pane;
use crate::panes::strip::tracking::focus::open_chats::composers_showing;
use crate::panes::surface::content::setting::settings_lookup::settings_of;
use crate::panes::surface::kinds::core::core_panes::THREAD_ID;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub(crate) struct ClosedTab {
    pub(crate) tab: Tab,
    pub(crate) at: usize,
}

impl ClosedTab {
    pub(crate) fn restorable(
        &self,
        layout: &Layout,
        known: (&dyn KnownChats, &str),
    ) -> Option<Self> {
        let panes = self.tab.pane_ids().into_iter();
        let stays_closed = |pane: &PaneId| {
            let held = self.tab.pane(pane);
            held.is_some_and(|held| !self.may_return(held, layout, known))
        };
        let gone: Vec<PaneId> = panes.filter(stays_closed).collect();
        let tab = match self.tab.clone().without(gone) {
            Ok(tab) => tab?,
            Err(error) => {
                tracing::warn!(%error, "a closed tab could not be pruned");
                return None;
            },
        };
        let kept = Self { tab, at: self.at };
        (kept.has_chat() || !self.has_chat()).then_some(kept)
    }

    pub(crate) fn has_chat(&self) -> bool {
        let mut panes = self.tab.pane_ids().into_iter();
        panes.any(|pane| {
            self.tab
                .pane(&pane)
                .is_some_and(|held| held.type_id.is_chat())
        })
    }

    pub(crate) fn chats(&self) -> Vec<String> {
        let panes = self.tab.pane_ids().into_iter();
        let thread = |pane: PaneId| {
            let held = self.tab.pane(&pane).filter(|held| held.type_id.is_chat())?;
            held.params.get(THREAD_ID).map(str::to_owned)
        };
        panes.filter_map(thread).collect()
    }

    pub(crate) fn supersedes(
        &self,
        older: &Self,
    ) -> bool {
        let (newer, older) = (self.chats(), older.chats());
        !older.is_empty() && older.iter().all(|chat| newer.contains(chat))
    }

    fn may_return(
        &self,
        held: &PaneInstance,
        layout: &Layout,
        (chats, active): (&dyn KnownChats, &str),
    ) -> bool {
        if held.type_id.is_settings() {
            let home = Some(self.tab.space()).filter(|home| !home.is_empty());
            return settings_of(layout, home.unwrap_or(active)).is_none();
        }
        let Some(chat) = held.params.get(THREAD_ID) else {
            return true;
        };
        if !chats.has_chat(chat) {
            return false;
        }
        if !held.type_id.is_chat() {
            return layout.find_pane(&held.type_id, &held.params).is_none();
        }
        let composed = composers_showing(layout, &[chat.to_owned()]);
        chat_pane(layout, chat).is_none() && composed.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
    use crate::system::test_support::{ShellRig, open_chat, open_chat_beside, shell_rig};

    fn closed_split() -> (ShellRig, ClosedTab) {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        open_chat_beside(&mut rig.shell, "t2");
        let tab = rig.shell.layout().tabs()[0].clone();
        let id = tab.id();
        rig.shell.apply(vec![layout::Command::CloseTab { tab: id }]);
        (rig, ClosedTab { tab, at: 0 })
    }

    fn chats(
        rig: &ShellRig,
        closed: &ClosedTab,
    ) -> Option<String> {
        let kept = closed.restorable(rig.shell.layout(), (rig.space.as_ref(), ""))?;
        let panes = kept.tab.pane_ids().into_iter();
        let chats = panes.filter_map(|pane| kept.tab.pane(&pane)?.params.get(THREAD_ID));
        Some(chats.collect::<Vec<_>>().join("+"))
    }

    fn compose(
        rig: &mut ShellRig,
        thread: &str,
    ) {
        let instance = PaneInstance {
            pane_id: PaneId::new("composer").unwrap(),
            type_id: chat_type().unwrap(),
            params: chat_params(thread).unwrap(),
            state: protocol::PaneState::default(),
        };
        let space = layout::SpaceId::default();
        rig.shell
            .apply(vec![layout::Command::Compose { space, instance }]);
    }

    type Since = (&'static str, fn(&mut ShellRig), Option<&'static str>);

    const CASES: [Since; 5] = [
        ("nothing", |_| {}, Some("t1+t2")),
        (
            "t1 opened",
            |rig| open_chat(&mut rig.shell, "t1"),
            Some("t2"),
        ),
        ("t2 composed", |rig| compose(rig, "t2"), Some("t1")),
        ("t1 deleted", |rig| rig.space.delete("t1"), Some("t2")),
        (
            "both deleted",
            |rig| {
                rig.space.delete("t1");
                rig.space.delete("t2");
            },
            None,
        ),
    ];

    #[test]
    fn only_the_chats_that_still_exist_and_are_not_open_elsewhere_return() {
        for (name, change, expected) in CASES {
            let (mut rig, closed) = closed_split();
            change(&mut rig);
            assert_eq!(chats(&rig, &closed).as_deref(), expected, "{name}");
        }
    }

    #[test]
    fn a_settings_tab_returns_only_while_its_space_has_none() {
        let mut rig = shell_rig();
        rig.shell.open_settings();
        let tab = rig.shell.layout().tabs()[0].clone();
        let closed = ClosedTab { tab, at: 0 };
        let returns = |rig: &ShellRig| {
            let found = closed.restorable(rig.shell.layout(), (rig.space.as_ref(), ""));
            found.is_some()
        };
        assert!(!returns(&rig), "settings is already open");
        let tab = closed.tab.id();
        rig.shell.apply(vec![layout::Command::CloseTab { tab }]);
        assert!(returns(&rig));
    }
}
