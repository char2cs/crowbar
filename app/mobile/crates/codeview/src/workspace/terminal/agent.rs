use gpui::{Context, Entity, Window};
use protocol::PaneId;

use crate::terminal_page::TerminalPage;
use crate::workspace::Workspace;
use crate::workspace::part::trouble::Trouble as _;

const AGENT: &str = "agent-";

impl Workspace {
    pub fn agent_terminal(
        &self,
        (thread, session): (&str, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Entity<TerminalPage>> {
        let pane =
            PaneId::new(format!("{AGENT}{thread}")).or_tell("naming the agent's terminal")?;
        let view = self.terminals.borrow_session(&pane, (thread, session), cx);
        let view = view.or_tell("showing the agent's terminal")?;
        Some(Self::page_over(view, window, cx))
    }

    pub(crate) fn thread_of(
        &self,
        terminal: &PaneId,
    ) -> Option<String> {
        let owner = self.ids.owner_of(terminal);
        let owner = owner.map(|owner| owner.chat().to_owned());
        owner.or_else(|| Some(terminal.as_str().strip_prefix(AGENT)?.to_owned()))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_agent_s_terminal_is_no_tab_and_takes_the_same_keys(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let view = screen.agent_terminal("t1", "agent-session");
        assert_eq!(screen.tabs(), ["New tab"]);
        screen.show(&view);
        let offered = screen.offered_keys();
        assert!(offered.contains(&"escape".to_owned()), "{offered:?}");
    }
}
