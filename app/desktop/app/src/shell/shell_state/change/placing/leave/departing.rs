use layout::{Command, Layout, SpaceId, Tab, TabId};
use protocol::PaneId;

use crate::panes::strip::ide::tab::tab_scope::TabScope;
use crate::panes::strip::tracking::focus::focused_chat::chat_of_pane;
use crate::panes::strip::tracking::focus::{group_focus, open_chats};
use crate::panes::surface::kinds::core::core_panes::THREAD_ID;
use crate::panes::surface::kinds::host::pane_opener::move_to_new_tab;
use crate::shell::shell_state::ShellState;

type Departures<'a> = (&'a [String], &'a [String]);

impl ShellState {
    pub(crate) fn departing(
        &self,
        departures: Departures<'_>,
        scope: TabScope,
    ) -> Vec<Command> {
        let layout = self.history.layout();
        let leaving = self.panes_leaving(departures, scope);
        let handovers = self.handovers(&leaving, departures.1);
        let closes = leaving.into_iter().map(|pane| Command::ClosePane { pane });
        let discards = composers_leaving(layout, departures);
        let discards = discards.into_iter().map(|pane| Command::Discard { pane });
        handovers
            .into_iter()
            .chain(closes)
            .chain(discards)
            .collect()
    }

    fn panes_leaving(
        &self,
        (chats, spaces): Departures<'_>,
        scope: TabScope,
    ) -> Vec<PaneId> {
        let layout = self.history.layout();
        let tops = layout.tabs().iter().flat_map(group_focus::listed);
        let leaves = |top: &PaneId| self.leaves(top, (chats, spaces), scope);
        let mut leaving: Vec<PaneId> = tops.filter(leaves).collect();
        let shown = open_chats::panes_showing(layout, chats);
        let elsewhere: Vec<PaneId> = shown
            .into_iter()
            .filter(|pane| !leaving.contains(pane))
            .collect();
        leaving.extend(elsewhere);
        leaving
    }

    fn leaves(
        &self,
        top: &PaneId,
        (chats, spaces): Departures<'_>,
        scope: TabScope,
    ) -> bool {
        if let Some(space) = self.space_of_pane(top) {
            return named(spaces, &space);
        }
        let layout = self.history.layout();
        let unheard = chat_of_pane(layout, top).is_some_and(|chat| !named(chats, &chat));
        if unheard && scope == TabScope::All {
            return false;
        }
        let owner = layout.tab_of(top).map(Tab::space);
        owner.is_some_and(|owner| named(spaces, owner))
    }

    fn handovers(
        &self,
        leaving: &[PaneId],
        spaces: &[String],
    ) -> Vec<Command> {
        let tabs = self.history.layout().tabs().iter();
        let orphaned = tabs.filter(|tab| named(spaces, tab.space()));
        orphaned
            .filter_map(|tab| self.handover(tab, leaving, spaces))
            .collect()
    }

    fn handover(
        &self,
        tab: &Tab,
        leaving: &[PaneId],
        spaces: &[String],
    ) -> Option<Command> {
        let tops = group_focus::listed(tab).into_iter();
        let mut staying = tops.filter(|top| !leaving.contains(top)).peekable();
        staying.peek()?;
        let mut known = staying.filter_map(|top| self.space_of_pane(&top));
        let heir = known.find(|space| !named(spaces, space));
        let heir = heir.unwrap_or_else(|| self.space.active());
        Some(Command::AdoptSpace {
            tab: tab.id(),
            space: SpaceId::new(heir),
        })
    }

    pub(crate) fn bring_into_view(
        &mut self,
        closes: &[Command],
        gone: &[String],
    ) {
        let space = SpaceId::new(self.space.active());
        let layout = self.history.layout();
        let shown = layout.showing(space.as_str()).map(Tab::id);
        let stranded = closes.iter();
        let stranded: Vec<(PaneId, String)> = stranded
            .filter_map(|command| stranded_by(layout, command, (gone, shown)))
            .collect();
        let serials = self.serials.clone();
        let moves = stranded.into_iter();
        let moves = moves.flat_map(|(pane, title)| {
            move_to_new_tab((serials.next_tab(), space.clone()), pane, title)
        });
        self.apply_unasked(moves.collect());
    }
}

fn stranded_by(
    layout: &Layout,
    command: &Command,
    (gone, shown): (&[String], Option<TabId>),
) -> Option<(PaneId, String)> {
    let Command::ClosePane { pane } = command else {
        return None;
    };
    let tab = layout.tab_of(pane)?;
    let out_of_view = named(gone, tab.space()) || shown != Some(tab.id());
    let stranded = !gone.is_empty() && out_of_view;
    stranded.then(|| (pane.clone(), tab.title().to_owned()))
}

fn named(
    names: &[String],
    name: &str,
) -> bool {
    names.iter().any(|gone| gone == name)
}

fn composers_leaving(
    layout: &Layout,
    (chats, spaces): Departures<'_>,
) -> Vec<PaneId> {
    let leaves = |(space, held): &(&SpaceId, &layout::PaneInstance)| {
        let of_chat = held.params.get(THREAD_ID);
        let departed = of_chat.is_some_and(|chat| named(chats, chat));
        departed || named(spaces, space.as_str())
    };
    let composers = layout.composers().filter(leaves);
    composers.map(|(_, held)| held.pane_id.clone()).collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
    use crate::system::test_support::{ShellRig, open_chat, open_chat_beside, shell_rig};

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
            let closing = rig
                .shell
                .departing((&owned(chats), &owned(spaces)), TabScope::Project);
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
        let closing = rig.shell.departing((&[], &gone), TabScope::Project);
        let pane = rig.shell.layout().tabs()[1].pane_ids()[0].clone();
        rig.shell.bring_into_view(&closing, &gone);
        let layout = rig.shell.layout();
        let moved = layout.tab_of(&pane).map(|tab| (tab.id(), tab.space()));
        assert_eq!(moved.map(|(_, space)| space), Some("p1"));
        let shown = rig.shell.showing().map(Tab::id);
        assert_eq!(shown, moved.map(|(id, _)| id), "and is shown");
        assert_eq!(rig.shell.layout().tabs().len(), 2, "no empty tab is left");
    }

    fn mixed() -> ShellRig {
        let mut rig = shell_rig();
        rig.space.select("p1");
        for (thread, space) in [("t1", "p1"), ("t2", "p2")] {
            rig.space.know((thread, space));
        }
        open_chat(&mut rig.shell, "t1");
        open_chat_beside(&mut rig.shell, "t2");
        open_chat_beside(&mut rig.shell, "unheard");
        rig
    }

    fn mixed_held(shell: &ShellState) -> String {
        let layout = shell.layout();
        let tabs = layout.tabs().iter().map(|tab| {
            let panes = tab.pane_ids().into_iter();
            let chats = panes.filter_map(|pane| tab.pane(&pane)?.params.get(THREAD_ID));
            format!("{}:{}", tab.space(), chats.collect::<Vec<_>>().join("+"))
        });
        tabs.collect::<Vec<_>>().join(" ")
    }

    type MixedCase = (&'static str, Leaving, TabScope, &'static str);

    const MIXED: [MixedCase; 6] = [
        (
            "the visitor's space",
            (&[], &["p2"]),
            TabScope::All,
            "p1:t1+unheard",
        ),
        (
            "the owner's space",
            (&[], &["p1"]),
            TabScope::All,
            "p2:unheard+t2",
        ),
        (
            "both known spaces keep the unheard chat",
            (&[], &["p1", "p2"]),
            TabScope::All,
            "p9:unheard",
        ),
        (
            "the visitor's chat",
            (&["t2"], &[]),
            TabScope::All,
            "p1:t1+unheard",
        ),
        (
            "the owner takes unheard chats when tabs are per space",
            (&[], &["p1"]),
            TabScope::Project,
            "p2:t2",
        ),
        (
            "a chat departing with its space",
            (&["t1"], &["p1"]),
            TabScope::All,
            "p2:unheard+t2",
        ),
    ];

    #[test]
    fn a_departure_closes_only_its_own_panes_and_hands_a_shared_tab_to_a_survivor() {
        for (name, (chats, spaces), scope, held) in MIXED {
            let mut rig = mixed();
            rig.space.select("p9");
            let leaving = (owned(chats), owned(spaces));
            let closing = rig.shell.departing((&leaving.0, &leaving.1), scope);
            rig.shell.apply(closing);
            assert_eq!(mixed_held(&rig.shell), held, "{name}");
        }
    }
}
