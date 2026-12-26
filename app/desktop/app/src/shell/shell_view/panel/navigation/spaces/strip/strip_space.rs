use gpui::Context;
use layout::{Command, Layout, SpaceId, TabId};
use sidebar::Sink as _;

use crate::shell::shell_view::ShellView;

mod reopen;
mod tab_menu;
#[cfg(test)]
mod test_support;

impl ShellView {
    pub(crate) fn apply_listed(
        &mut self,
        commands: &[Command],
        cx: &mut Context<'_, Self>,
    ) {
        let listed: Vec<TabId> = self.tabs.read(cx).listed().collect();
        let commands = self.state.at_listed_places(commands, &listed);
        self.apply_from_strip(&commands, cx);
    }

    pub(crate) fn apply_from_strip(
        &mut self,
        commands: &[Command],
        cx: &mut Context<'_, Self>,
    ) {
        let active = self.state.space();
        let commands = self.state.sent_home(made_in(commands, &active));
        let reached = commands.iter().rev().find_map(destination);
        self.apply_guarded(commands, cx);
        if let Some(tab) = reached {
            self.show_space_reached(tab);
        }
    }

    pub(crate) fn show_space_reached(
        &mut self,
        tab: TabId,
    ) {
        let active = self.state.space();
        if let Some(space) = space_to_visit(tab, self.state.layout(), &active) {
            self.choose_space(&space);
        }
    }

    pub(crate) fn choose_space(
        &mut self,
        space: &str,
    ) {
        let select = sidebar::Command::SelectProject(space.into());
        if let Err(error) = self.data.commands(store::Follower::MAIN).dispatch(select) {
            return tracing::warn!(%error, "the switch to the tab's space was refused");
        }
        space.clone_into(&mut self.theme_memory.followed.chosen);
    }

    pub(crate) fn keep_showing(
        &mut self,
        (tab, before): (TabId, String),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(heir) = self.owner_of(tab).filter(|heir| *heir != before) else {
            return;
        };
        self.choose_space(&heir);
        self.apply_guarded(vec![Command::ActivateTab { tab }], cx);
    }

    pub(crate) fn owner_of(
        &self,
        tab: TabId,
    ) -> Option<String> {
        let held = self.state.layout().tab(tab);
        held.map(|tab| tab.space().to_owned())
    }
}

fn made_in(
    commands: &[Command],
    active: &str,
) -> Vec<Command> {
    commands
        .iter()
        .cloned()
        .map(|command| in_active(command, active))
        .collect()
}

fn in_active(
    command: Command,
    active: &str,
) -> Command {
    match command {
        Command::AddTab { id, title, space } if space.is_unowned() => Command::AddTab {
            id,
            title,
            space: SpaceId::new(active),
        },
        other => other,
    }
}

fn destination(command: &Command) -> Option<TabId> {
    match command {
        Command::ActivateTab { tab } => Some(*tab),
        Command::MovePaneToTab { to, .. } => Some(*to),
        Command::DetachPane { new_tab, .. } => Some(*new_tab),
        _ => None,
    }
}

fn space_to_visit(
    reached: TabId,
    layout: &Layout,
    active: &str,
) -> Option<String> {
    let space = layout.tab(reached)?.space();
    (!space.is_empty() && space != active).then(|| space.to_owned())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn add(
        id: u64,
        space: &str,
    ) -> Command {
        Command::AddTab {
            id: TabId(id),
            title: String::new(),
            space: SpaceId::new(space),
        }
    }

    fn layout() -> Layout {
        let mut layout = Layout::default();
        for (id, space) in [(1, "p1"), (2, "p2"), (3, "")] {
            layout.apply(add(id, space)).unwrap();
        }
        layout
    }

    type Case = (&'static str, u64, Option<&'static str>);

    const CASES: &[Case] = &[
        ("a tab of another space", 2, Some("p2")),
        ("a tab of the active space", 1, None),
        ("a tab with no space yet", 3, None),
    ];

    #[test]
    fn activating_a_tab_of_another_space_visits_that_space() {
        for (name, tab, visited) in CASES {
            let activate = Command::ActivateTab { tab: TabId(*tab) };
            let reached = destination(&activate).expect("a destination");
            let space = space_to_visit(reached, &layout(), "p1");
            assert_eq!(space.as_deref(), *visited, "{name}");
        }
    }

    #[test]
    fn a_tab_the_strip_makes_belongs_to_the_active_space() {
        let made = made_in(&[add(9, "")], "p1");
        let space = match made.first() {
            Some(Command::AddTab { space, .. }) => space.as_str(),
            _ => "",
        };
        assert_eq!(space, "p1", "stamped");
    }
}
