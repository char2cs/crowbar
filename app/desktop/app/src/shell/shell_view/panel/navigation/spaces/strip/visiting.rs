use gpui::Context;
use layout::Tab;
use protocol::{PaneTypeId, Params};

use crate::panes::strip::ide::tab::tab_scope::TabScope;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::spaces::strip::followed::Followed;

impl ShellView {
    pub(crate) fn follow_focused_space(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.visit_focused_space(cx);
        let active = self.data.active_project();
        if active == self.theme_memory.panel_space {
            return;
        }
        self.theme_memory.panel_space = active;
        self.follow_panel_status();
    }

    fn visit_focused_space(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let followed = self.focused_visit();
        if followed == self.theme_memory.followed {
            return;
        }
        let held = &self.theme_memory.followed.chosen;
        let picked = !held.is_empty() && *held != followed.chosen;
        let before = self.data.active_project();
        self.data
            .visit(followed.visit.as_deref().filter(|_| !picked));
        self.theme_memory.followed = followed;
        if self.data.active_project() == before {
            return;
        }
        self.sidebar.update(cx, sidebarview::Sidebar::data_changed);
        self.apply_space_theme(cx);
    }

    pub(crate) fn follow_opened(
        &mut self,
        (type_id, params): (&PaneTypeId, &Params),
        born: Option<&str>,
    ) {
        let layout = self.state.layout();
        let home = match layout.find_pane(type_id, params) {
            Some(held) => {
                let tab = layout.tab_of(&held.pane_id);
                tab.map(|tab| tab.space().to_owned())
            },
            None => self.unheld_home(params, born),
        };
        let chosen = self.state.space();
        if let Some(space) = home.filter(|space| !space.is_empty() && *space != chosen) {
            self.choose_space(&space);
        }
    }

    pub(crate) fn visits(
        &self,
        space: &str,
    ) -> bool {
        self.data.visited_project().as_deref() == Some(space)
    }

    fn unheld_home(
        &self,
        params: &Params,
        born: Option<&str>,
    ) -> Option<String> {
        let visited = self.data.visited_project();
        let Some(own) = self.state.space_of_chat(params) else {
            return born.map(str::to_owned).or(visited);
        };
        visited.filter(|visited| *visited == own)
    }

    fn focused_visit(&self) -> Followed {
        let together = self.tab_scope() == TabScope::All;
        let chosen = self.state.space();
        let Some(pane) = self.state.docked_showing().and_then(Tab::focused).cloned() else {
            let nothing = Followed::default();
            return Followed { chosen, ..nothing };
        };
        let space = self.state.space_of_pane(&pane);
        let visit = space.filter(|space| together && *space != chosen);
        Followed {
            pane: Some(pane),
            visit,
            chosen,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::{Command, TabId};
    use protocol::PaneId;

    use crate::panes::strip::tracking::focus::open_chats::panes_showing;
    use crate::panes::surface::kinds::core::core_panes::chat_params;
    use crate::shell::shell_view::test_support::{OTHER, list_tabs, listed, switch_to};
    use crate::shell::shell_view::test_support::{Opened, SPACE};

    struct Mixed {
        opened: Opened,
        own: PaneId,
        visitor: PaneId,
    }

    fn mixed(
        cx: &mut TestAppContext,
        scope: &str,
    ) -> Mixed {
        let mut opened = listed(cx);
        opened.space.know(("t1", SPACE));
        opened.space.know(("t2", OTHER));
        list_tabs(&mut opened, scope);
        let own = opened.pane.clone();
        let visitor = opened.shell.update(&mut opened.window, |shell, cx| {
            crate::system::test_support::open_chat_beside(&mut shell.state, "t2");
            let visitor = panes_showing(shell.state.layout(), &["t2".to_owned()]);
            shell.apply_guarded(vec![Command::FocusPane { pane: own.clone() }], cx);
            visitor[0].clone()
        });
        Mixed {
            opened,
            own,
            visitor,
        }
    }

    fn run(
        opened: &mut Opened,
        command: Command,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![command], cx);
        });
        opened.window.run_until_parked();
    }

    fn focus(
        opened: &mut Opened,
        pane: &PaneId,
    ) {
        run(opened, Command::FocusPane { pane: pane.clone() });
    }

    fn open(
        opened: &mut Opened,
        chat: &str,
    ) {
        let params = chat_params(chat);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_chat(params, None, cx);
        });
        opened.window.run_until_parked();
    }

    type Seen = (Option<String>, Option<String>, Option<TabId>);

    fn seen(opened: &mut Opened) -> Seen {
        opened.shell.read_with(&opened.window, |shell, cx| {
            let tab = shell.layout.read(cx).shown_tab();
            (
                shell.data.active_project(),
                shell.data.chosen_project(),
                tab,
            )
        })
    }

    fn at(
        opened: &mut Opened,
        (active, chosen): (&str, &str),
    ) {
        let (shown, picked, _) = seen(opened);
        assert_eq!(
            (shown.as_deref(), picked.as_deref()),
            (Some(active), Some(chosen))
        );
    }

    const SCOPES: &[(&str, &str)] = &[("all", OTHER), ("project", SPACE)];

    #[gpui::test]
    fn focusing_a_visitor_shows_its_space_only_while_tabs_are_listed_together(
        cx: &mut TestAppContext
    ) {
        for (scope, space) in SCOPES {
            let mut mixed = mixed(&mut *cx, scope);
            at(&mut mixed.opened, (SPACE, SPACE));
            let tab = seen(&mut mixed.opened).2;
            focus(&mut mixed.opened, &mixed.visitor);
            at(&mut mixed.opened, (space, SPACE));
            assert_eq!(seen(&mut mixed.opened).2, tab, "{scope}: the tab stays");
            focus(&mut mixed.opened, &mixed.own);
            at(&mut mixed.opened, (SPACE, SPACE));
        }
    }

    #[gpui::test]
    fn a_pick_holds_until_focus_moves_and_focus_that_moves_by_itself_is_followed(
        cx: &mut TestAppContext
    ) {
        let mut mixed = mixed(cx, "all");
        focus(&mut mixed.opened, &mixed.visitor);
        switch_to(&mut mixed.opened, SPACE);
        at(&mut mixed.opened, (SPACE, SPACE));
        focus(&mut mixed.opened, &mixed.own);
        focus(&mut mixed.opened, &mixed.visitor);
        at(&mut mixed.opened, (OTHER, SPACE));
        run(
            &mut mixed.opened,
            Command::ClosePane {
                pane: mixed.visitor,
            },
        );
        at(&mut mixed.opened, (SPACE, SPACE));
    }

    #[gpui::test]
    fn a_picked_space_is_shown_though_its_tab_focuses_a_visitor(cx: &mut TestAppContext) {
        let mut mixed = mixed(cx, "all");
        focus(&mut mixed.opened, &mixed.visitor);
        switch_to(&mut mixed.opened, OTHER);
        switch_to(&mut mixed.opened, SPACE);
        at(&mut mixed.opened, (SPACE, SPACE));
        focus(&mut mixed.opened, &mixed.own);
        focus(&mut mixed.opened, &mixed.visitor);
        at(&mut mixed.opened, (OTHER, SPACE));
    }

    #[gpui::test]
    fn what_is_opened_from_a_visited_sidebar_gets_that_space_s_own_tab(cx: &mut TestAppContext) {
        let mut mixed = mixed(cx, "all");
        focus(&mut mixed.opened, &mixed.visitor);
        open(&mut mixed.opened, "t2");
        at(&mut mixed.opened, (OTHER, SPACE));
        open(&mut mixed.opened, "just-made");
        at(&mut mixed.opened, (OTHER, OTHER));
    }

    fn made_in(project: &str) -> store::Outcome {
        let (chat, project) = ("just-made".into(), project.into());
        store::Outcome::OpenChat { chat, project }
    }

    fn picked_after_a_chat_made_in(
        cx: &mut TestAppContext,
        born: &str,
    ) -> Option<String> {
        let mut mixed = mixed(cx, "all");
        focus(&mut mixed.opened, &mixed.visitor);
        let shell = mixed.opened.shell.clone();
        let outcome = made_in(born);
        shell.update_in(&mut mixed.opened.window, |shell, window, cx| {
            shell.on_data_outcome(outcome, window, cx);
        });
        mixed.opened.window.run_until_parked();
        let (_, picked, _) = seen(&mut mixed.opened);
        picked
    }

    #[gpui::test]
    fn a_new_chat_opens_where_it_was_made_before_its_record_arrives(cx: &mut TestAppContext) {
        for born in [SPACE, OTHER] {
            let picked = picked_after_a_chat_made_in(&mut *cx, born);
            assert_eq!(picked.as_deref(), Some(born), "born in {born}");
        }
    }
}
