use layout::{Command, Layout, PaneGroup, SpaceId, Tab, TabId};
use protocol::PaneId;

use crate::panes::kinds::core_panes::THREAD_ID;
use crate::panes::tracking::open_chats;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn departing(
        &self,
        chats: &[String],
        spaces: &[String],
    ) -> Vec<Command> {
        let layout = self.history.layout();
        let closes = panes_leaving(layout, (chats, spaces));
        let closes = closes.into_iter().map(|pane| Command::ClosePane { pane });
        let discards = composers_leaving(layout, (chats, spaces));
        let discards = discards.into_iter().map(|pane| Command::Discard { pane });
        closes.chain(discards).collect()
    }

    pub(crate) fn bring_into_view(
        &mut self,
        closes: &[Command],
        gone: &[String],
    ) {
        let space = SpaceId::new(self.space.active());
        let layout = self.history.layout();
        let stranded = closes.iter();
        let stranded: Vec<(PaneId, String)> = stranded
            .filter_map(|command| stranded_by(layout, command, gone))
            .collect();
        let serials = self.serials.clone();
        let moves = stranded.into_iter();
        let moves = moves.flat_map(|held| moved(held, (serials.next_tab(), space.clone())));
        self.apply(moves.collect());
    }
}

fn stranded_by(
    layout: &Layout,
    command: &Command,
    gone: &[String],
) -> Option<(PaneId, String)> {
    let Command::ClosePane { pane } = command else {
        return None;
    };
    let tab = layout.tab_of(pane)?;
    let left = gone.iter().any(|name| name == tab.space());
    left.then(|| (pane.clone(), tab.title().to_owned()))
}

fn moved(
    (pane, title): (PaneId, String),
    (id, space): (TabId, SpaceId),
) -> [Command; 2] {
    let add = Command::AddTab { id, title, space };
    let carry = Command::MovePaneToTab {
        pane,
        to: id,
        placement: None,
    };
    [add, carry]
}

fn panes_leaving(
    layout: &Layout,
    (chats, spaces): (&[String], &[String]),
) -> Vec<PaneId> {
    let gone = |tab: &&Tab| spaces.iter().any(|space| space == tab.space());
    let tabs = layout.tabs().iter().filter(gone);
    let mut leaving: Vec<PaneId> = tabs.flat_map(group_tops).collect();
    let shown = open_chats::panes_showing(layout, chats);
    let elsewhere: Vec<PaneId> = shown
        .into_iter()
        .filter(|pane| !leaving.contains(pane))
        .collect();
    leaving.extend(elsewhere);
    leaving
}

fn group_tops(tab: &Tab) -> Vec<PaneId> {
    let panes = tab.pane_ids().into_iter();
    let tops = |pane: &PaneId| tab.group_of(pane).and_then(PaneGroup::top) == Some(pane);
    panes.filter(tops).collect()
}

fn composers_leaving(
    layout: &Layout,
    (chats, spaces): (&[String], &[String]),
) -> Vec<PaneId> {
    let leaves = |(space, held): &(&SpaceId, &layout::PaneInstance)| {
        let of_chat = held.params.get(THREAD_ID);
        let departed = of_chat.is_some_and(|chat| chats.iter().any(|gone| gone == chat));
        departed || spaces.iter().any(|gone| gone == space.as_str())
    };
    let composers = layout.composers().filter(leaves);
    composers.map(|(_, held)| held.pane_id.clone()).collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::kinds::core_panes::{chat_params, chat_type};
    use crate::test_support::{ShellRig, open_chat, shell_rig};

    fn draft_in(
        space: &str,
        pane: &str,
    ) -> Command {
        let instance = layout::PaneInstance {
            pane_id: PaneId::new(pane).unwrap(),
            type_id: chat_type().unwrap(),
            params: chat_params(&format!("draft-{pane}")).unwrap(),
            state: protocol::PaneState::default(),
        };
        Command::Compose {
            space: SpaceId::new(space),
            instance,
        }
    }

    fn two_spaces() -> ShellRig {
        let mut rig = shell_rig();
        for (space, thread, draft) in [("p1", "t1", "n"), ("p2", "t2", "m")] {
            rig.space.select(space);
            rig.space.know((thread, space));
            open_chat(&mut rig.shell, thread);
            rig.shell.apply(vec![draft_in(space, draft)]);
        }
        rig.space.select("p1");
        rig
    }

    fn spaces_held(shell: &ShellState) -> (Vec<String>, Vec<String>) {
        let layout = shell.layout();
        let tabs = layout.tabs().iter().map(|tab| tab.space().to_owned());
        let composers = layout.composers();
        let composers = composers.map(|(space, _)| space.as_str().to_owned());
        (tabs.collect(), composers.collect())
    }

    type Leaving = (&'static [&'static str], &'static [&'static str]);

    type Case = (&'static str, Leaving, &'static str, &'static str);

    const CASES: [Case; 4] = [
        ("a space", (&[], &["p2"]), "p1", "p1"),
        ("a space with its chat", (&["t2"], &["p2"]), "p1", "p1"),
        ("a chat", (&["t2"], &[]), "p1", "p1 p2"),
        ("a composer's chat", (&["draft-m"], &[]), "p1 p2", "p1"),
    ];

    fn owned(names: &[&str]) -> Vec<String> {
        names.iter().map(|name| (*name).to_owned()).collect()
    }

    #[test]
    fn what_departs_takes_its_tabs_and_composers_once_and_no_others() {
        for (name, (chats, spaces), tabs, composers) in CASES {
            let mut rig = two_spaces();
            let closing = rig.shell.departing(&owned(chats), &owned(spaces));
            let mut once = closing.clone();
            once.dedup();
            assert_eq!(once, closing, "{name}: each named once");
            rig.shell.apply(closing);
            let (held_tabs, held_composers) = spaces_held(&rig.shell);
            assert_eq!(held_tabs.join(" "), tabs, "{name}: tabs");
            assert_eq!(held_composers.join(" "), composers, "{name}: composers");
        }
    }

    #[test]
    fn a_pane_asked_about_leaves_its_departed_space_for_the_active_one() {
        let mut rig = two_spaces();
        let gone = vec!["p2".to_owned()];
        let closing = rig.shell.departing(&[], &gone);
        let pane = rig.shell.layout().tabs()[1].pane_ids()[0].clone();
        rig.shell.bring_into_view(&closing, &gone);
        let layout = rig.shell.layout();
        let moved = layout.tab_of(&pane).map(|tab| (tab.id(), tab.space()));
        assert_eq!(moved.map(|(_, space)| space), Some("p1"));
        let shown = rig.shell.showing().map(Tab::id);
        assert_eq!(shown, moved.map(|(id, _)| id), "and is shown");
        assert_eq!(rig.shell.layout().tabs().len(), 2, "no empty tab is left");
    }
}
