use layout::{Command, Layout, Placement, TabId};

use crate::error::Result;
use crate::panes::strip::tracking::focus::group_focus;
use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
use crate::panes::surface::kinds::host::pane_opener::{
    open_at, open_view_commands, promote_composer,
};
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn drop_tab(
        &mut self,
        tab: TabId,
        (onto, placement): (TabId, Placement),
    ) {
        let commands = moves_of_chats(self.history.layout(), tab, (onto, &placement));
        self.apply(commands);
    }

    pub(crate) fn open_chat_at(
        &mut self,
        chat: &str,
        (tab, placement): (TabId, Placement),
    ) {
        match self.drop_commands(chat, (tab, placement)) {
            Ok(commands) => self.apply(commands),
            Err(error) => tracing::warn!(%error, "could not open the dropped chat"),
        }
    }

    fn drop_commands(
        &self,
        chat: &str,
        at: (TabId, Placement),
    ) -> Result<Vec<Command>> {
        let (type_id, params) = (chat_type()?, chat_params(chat)?);
        let layout = self.history.layout();
        let mut commands = promote_composer(layout, (&type_id, &params), &self.serials)?;
        commands.push(open_at((type_id, params), at, &self.serials)?);
        Ok(commands)
    }

    pub(crate) fn open_chat_between(
        &mut self,
        chat: &str,
        (listed, gap): (&[TabId], usize),
    ) -> Option<TabId> {
        let order = order_without(self.history.layout(), None);
        let to_index = index_at_gap(&order, (listed, gap));
        let commands = match self.tab_commands(chat, to_index) {
            Ok(commands) => commands,
            Err(error) => {
                tracing::warn!(%error, "could not open the dropped chat");
                return None;
            },
        };
        let tab = commands.iter().find_map(made_tab);
        self.apply(commands);
        tab
    }

    pub(crate) fn at_listed_places(
        &self,
        commands: &[Command],
        listed: &[TabId],
    ) -> Vec<Command> {
        let layout = self.history.layout();
        let placed = |command| at_listed_place(layout, command, listed);
        commands.iter().map(placed).collect()
    }

    fn tab_commands(
        &self,
        chat: &str,
        to_index: usize,
    ) -> Result<Vec<Command>> {
        let view = (chat_type()?, chat_params(chat)?);
        let space = self.space_of(&view.1);
        let layout = self.history.layout();
        let mut commands = open_view_commands(layout, &space, view, &self.serials)?;
        let made = commands.iter().find_map(made_tab);
        commands.extend(made.map(|tab| Command::MoveTab { tab, to_index }));
        Ok(commands)
    }
}

fn moves_of_chats(
    layout: &Layout,
    tab: TabId,
    (onto, placement): (TabId, &Placement),
) -> Vec<Command> {
    let Some(dragged) = layout.tab(tab).filter(|_| tab != onto) else {
        return Vec::new();
    };
    group_focus::listed(dragged)
        .into_iter()
        .map(|pane| Command::MovePaneToTab {
            pane,
            to: onto,
            placement: Some(placement.clone()),
        })
        .collect()
}

fn at_listed_place(
    layout: &Layout,
    command: &Command,
    listed: &[TabId],
) -> Command {
    let Command::MoveTab { tab, to_index } = *command else {
        return command.clone();
    };
    let order = order_without(layout, Some(tab));
    let beside: Vec<TabId> = listed.iter().copied().filter(|id| *id != tab).collect();
    let to_index = index_at_gap(&order, (&beside, to_index));
    Command::MoveTab { tab, to_index }
}

fn order_without(
    layout: &Layout,
    moved: Option<TabId>,
) -> Vec<TabId> {
    let ids = layout.tabs().iter().map(layout::Tab::id);
    ids.filter(|id| Some(*id) != moved).collect()
}

fn index_at_gap(
    order: &[TabId],
    (listed, gap): (&[TabId], usize),
) -> usize {
    let position = |id: &TabId| order.iter().position(|held| held == id);
    let before = listed.get(gap).and_then(position);
    let after_last = || listed.last().and_then(position).map(|last| last + 1);
    before.or_else(after_last).unwrap_or(order.len())
}

fn made_tab(command: &Command) -> Option<TabId> {
    match command {
        Command::AddTab { id, .. } => Some(*id),
        Command::OpenComposed { tab, .. } => Some(*tab),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use layout::Edge;
    use protocol::PaneId;

    use super::*;
    use crate::system::test_support::{open_chat, shell_rig};

    fn chat_panes(shell: &ShellState) -> Vec<Vec<PaneId>> {
        shell
            .layout()
            .tabs()
            .iter()
            .map(layout::Tab::pane_ids)
            .collect()
    }

    fn dropped_beside_the_first_chat(edge: Edge) -> (Vec<Vec<PaneId>>, PaneId) {
        let mut rig = shell_rig();
        for chat in ["t1", "t2"] {
            rig.shell
                .open_view(chat_type().unwrap(), chat_params(chat).unwrap());
        }
        let tabs: Vec<TabId> = rig
            .shell
            .layout()
            .tabs()
            .iter()
            .map(layout::Tab::id)
            .collect();
        let target = chat_panes(&rig.shell)[0][0].clone();
        let placement = Placement {
            target: target.clone(),
            edge,
        };
        rig.shell.drop_tab(tabs[1], (tabs[0], placement));
        (chat_panes(&rig.shell), target)
    }

    #[test]
    fn a_view_tab_dropped_beside_a_pane_brings_its_chat_to_that_side() {
        const CASES: [(Edge, usize); 2] = [(Edge::Right, 0), (Edge::Left, 1)];
        for (edge, target_at) in CASES {
            let (views, target) = dropped_beside_the_first_chat(edge);
            assert_eq!(views.len(), 1, "{edge:?}: one view left: {views:?}");
            assert_eq!(views[0].len(), 2, "{edge:?}: both chats in it");
            assert_eq!(views[0][target_at], target, "{edge:?}: {views:?}");
        }
    }

    #[test]
    fn a_view_tab_dropped_on_itself_moves_nothing() {
        let mut rig = shell_rig();
        rig.shell
            .open_view(chat_type().unwrap(), chat_params("t1").unwrap());
        let tab = rig.shell.layout().tabs()[0].id();
        let target = chat_panes(&rig.shell)[0][0].clone();
        let placement = Placement {
            target,
            edge: Edge::Right,
        };
        let before = chat_panes(&rig.shell);
        rig.shell.drop_tab(tab, (tab, placement));
        assert_eq!(chat_panes(&rig.shell), before);
    }

    #[test]
    fn a_chat_dropped_on_a_pane_opens_beside_it_and_an_open_one_moves() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        open_chat(&mut rig.shell, "t2");
        let first = rig.shell.layout().tabs()[0].pane_ids()[0].clone();
        let tab = rig.shell.layout().tabs()[0].id();
        let placement = Placement {
            target: first,
            edge: Edge::Left,
        };
        rig.shell.open_chat_at("t3", (tab, placement.clone()));
        assert_eq!(rig.shell.layout().pane_count(), 3, "t3 opened");
        rig.shell.open_chat_at("t2", (tab, placement.clone()));
        assert_eq!(rig.shell.layout().pane_count(), 3, "t2 moved, not copied");
        let composing = compose_chat(&mut rig.shell, "t4");
        let tabs = rig.shell.layout().tabs().len();
        rig.shell.open_chat_at("t4", (tab, placement));
        let layout = rig.shell.layout();
        let held = layout.tab_of(&composing).map(layout::Tab::id);
        assert_eq!(held, Some(tab), "the composer's own pane moved there");
        assert_eq!((layout.pane_count(), layout.tabs().len()), (4, tabs));
    }

    fn compose_chat(
        shell: &mut ShellState,
        chat: &str,
    ) -> PaneId {
        let pane = PaneId::new("composing").unwrap();
        let instance = layout::PaneInstance {
            pane_id: pane.clone(),
            type_id: chat_type().unwrap(),
            params: chat_params(chat).unwrap(),
            state: protocol::PaneState::default(),
        };
        let space = layout::SpaceId::default();
        shell.apply(vec![Command::Compose { space, instance }]);
        pane
    }
}
