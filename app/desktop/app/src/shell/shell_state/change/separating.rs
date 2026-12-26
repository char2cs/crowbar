use std::collections::{BTreeMap, BTreeSet};

use layout::{Command, Edge, Placement, Rect, SpaceId, Tab, TabId};
use protocol::PaneId;

use crate::panes::strip::tracking::focus::focused_chat::chat_of_pane;
use crate::panes::strip::tracking::focus::group_focus;
use crate::panes::surface::kinds::host::pane_opener::move_to_new_tab;
use crate::shell::shell_state::ShellState;

type Neighbours<'a> = (&'a (Rect, PaneId), &'a (Rect, PaneId));
type Visitors = BTreeMap<(TabId, String), Vec<(Rect, PaneId)>>;

impl ShellState {
    pub(crate) fn space_of_pane(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let chat = chat_of_pane(self.history.layout(), pane)?;
        self.space.of_chat(&chat)
    }

    pub(crate) fn sent_home(
        &self,
        commands: Vec<Command>,
    ) -> Vec<Command> {
        let homed = commands.into_iter().flat_map(|command| {
            let follow = self.rehoming(&command);
            std::iter::once(command).chain(follow)
        });
        homed.collect()
    }

    fn rehoming(
        &self,
        command: &Command,
    ) -> Vec<Command> {
        let Command::DetachPane { pane, new_tab, .. } = command else {
            return Vec::new();
        };
        let source = self.history.layout().tab_of(pane);
        let own = self.space_of_pane(pane);
        let Some((source, own)) = source.zip(own).filter(|(tab, own)| tab.space() != own) else {
            return Vec::new();
        };
        let (tab, space) = (*new_tab, SpaceId::new(own));
        vec![
            Command::AdoptSpace { tab, space },
            Command::ActivateTab { tab: source.id() },
            Command::ActivateTab { tab },
        ]
    }

    pub(crate) fn separate_spaces(&mut self) -> bool {
        let visitors = self.visitors();
        if visitors.is_empty() {
            return false;
        }
        let shown = self.shown_by(&visitors);
        let serials = self.serials.clone();
        let moves = visitors.into_iter().flat_map(|((_, space), panes)| {
            moved_together((serials.next_tab(), SpaceId::new(space)), &panes)
        });
        self.run(moves.collect());
        let layout = self.history.layout();
        let kept = shown.into_iter().filter(|tab| layout.tab(*tab).is_some());
        let restore = kept.map(|tab| Command::ActivateTab { tab }).collect();
        self.run(restore);
        true
    }

    fn visitors(&self) -> Visitors {
        let tabs = self.history.layout().tabs().iter();
        let owned = tabs.filter(|tab| !tab.space().is_empty());
        let panes = owned.flat_map(|tab| {
            let placed = group_focus::placed(tab).into_iter();
            placed.map(move |pane| (tab, pane))
        });
        let visiting = panes.filter_map(|(tab, (at, pane))| {
            let space = self.space_of_pane(&pane)?;
            (space != tab.space()).then_some(((tab.id(), space), (at, pane)))
        });
        let mut grouped = Visitors::new();
        for (from, visitor) in visiting {
            grouped.entry(from).or_default().push(visitor);
        }
        grouped
    }

    fn shown_by(
        &self,
        visitors: &Visitors,
    ) -> Vec<TabId> {
        let spaces: BTreeSet<&str> = visitors.keys().map(|(_, space)| space.as_str()).collect();
        let layout = self.history.layout();
        let shown = spaces.into_iter().filter_map(|space| layout.showing(space));
        shown.map(Tab::id).collect()
    }
}

fn moved_together(
    (tab, space): (TabId, SpaceId),
    panes: &[(Rect, PaneId)],
) -> Vec<Command> {
    let Some((_, first)) = panes.first() else {
        return Vec::new();
    };
    let opened = move_to_new_tab((tab, space), first.clone(), String::new());
    let pairs = panes.iter().zip(panes.iter().skip(1));
    let beside = pairs.map(|neighbours| moved_beside(tab, neighbours));
    opened.into_iter().chain(beside).collect()
}

fn moved_beside(
    tab: TabId,
    neighbours: Neighbours<'_>,
) -> Command {
    let ((before, target), (after, pane)) = neighbours;
    let mut edge = Edge::Bottom;
    if after.x > before.x {
        edge = Edge::Right;
    }
    let target = target.clone();
    let placement = Some(Placement { target, edge });
    let pane = pane.clone();
    Command::MovePaneToTab {
        pane,
        to: tab,
        placement,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::surface::kinds::core::core_panes::THREAD_ID;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::system::test_support::{ShellRig, open_chat, open_chat_beside, shell_rig};

    fn mixed() -> ShellRig {
        let mut rig = shell_rig();
        for chat in [("t1", "p1"), ("t2", "p2"), ("t3", "p3"), ("t4", "p2")] {
            rig.space.know(chat);
        }
        rig.space.select("p1");
        open_chat(&mut rig.shell, "t1");
        for chat in ["t2", "unheard", "t3"] {
            open_chat_beside(&mut rig.shell, chat);
        }
        rig.shell
            .open_spec(PaneSpec::editor("t2", "src/a.rs").unwrap());
        open_chat(&mut rig.shell, "t4");
        rig
    }

    fn held(shell: &ShellState) -> Vec<String> {
        let tabs = shell.layout().tabs().iter().map(|tab| {
            let panes = tab.pane_ids().into_iter();
            let chats = panes.filter_map(|pane| tab.pane(&pane)?.params.get(THREAD_ID));
            format!("{}:{}", tab.space(), chats.collect::<Vec<_>>().join("+"))
        });
        tabs.collect()
    }

    fn shown(
        shell: &ShellState,
        space: &str,
    ) -> Option<TabId> {
        shell.layout().showing(space).map(Tab::id)
    }

    #[test]
    fn visitors_of_one_space_that_shared_a_tab_stay_split_together() {
        let mut rig = shell_rig();
        for chat in [("t1", "p1"), ("t2", "p2"), ("t4", "p2")] {
            rig.space.know(chat);
        }
        rig.space.select("p1");
        open_chat(&mut rig.shell, "t1");
        for chat in ["t2", "t4"] {
            open_chat_beside(&mut rig.shell, chat);
        }
        assert_eq!(held(&rig.shell), ["p1:t1+t4+t2"]);
        assert!(rig.shell.separate_spaces());
        assert_eq!(held(&rig.shell), ["p1:t1", "p2:t4+t2"]);
    }

    #[test]
    fn each_visiting_group_moves_to_its_own_tab_in_its_space_with_its_unsaved_text() {
        let mut rig = mixed();
        let layout = rig.shell.layout();
        let editor = layout.tabs()[0].pane_ids().into_iter().find(|pane| {
            let instance = layout.pane(pane).unwrap();
            !instance.type_id.is_chat()
        });
        let editor = editor.expect("the visitor's file");
        rig.shell.mark_dirty(editor.clone());
        let before = [shown(&rig.shell, "p1"), shown(&rig.shell, "p2")];
        assert!(rig.shell.separate_spaces(), "there are visitors");
        let mut tabs = held(&rig.shell);
        tabs.sort();
        assert_eq!(tabs, ["p1:t1+unheard", "p2:t2+t2", "p2:t4", "p3:t3"]);
        let after = [shown(&rig.shell, "p1"), shown(&rig.shell, "p2")];
        assert_eq!(after, before, "each space still shows its own tab");
        assert!(rig.shell.dirty().contains(&editor), "still unsaved");
        assert!(!rig.shell.separate_spaces(), "nothing left to move");
    }
}
