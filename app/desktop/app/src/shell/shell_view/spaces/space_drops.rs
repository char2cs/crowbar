use gpui::Context;
use layout::{Edge, Layout, Placement, TabId};
use ui::ToastKind;
use viewtabs::TabDrop;

use crate::panes::ide::tab_scope::TabScope;
use crate::panes::tracking::open_chats::panes_showing;
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice_key::NoticeKey;

const OTHER_SPACE: &str = "That chat belongs to a different space";

impl ShellView {
    pub(crate) fn drop_chat(
        &mut self,
        chat: &str,
        (tab, placement): (TabId, &Placement),
        cx: &mut Context<'_, Self>,
    ) {
        let dragged = self.data.chat_project(chat).unwrap_or_default();
        let target = space_of(self.state.layout(), tab).to_owned();
        if !self.refuses((&dragged, &target), cx) {
            self.state.open_chat_at(chat, (tab, placement.clone()));
        }
    }

    pub(crate) fn drop_chat_on_strip(
        &mut self,
        chat: &str,
        at: TabDrop,
        cx: &mut Context<'_, Self>,
    ) {
        if self.refuses_merge(chat, at, cx) {
            return;
        }
        let open = panes_showing(self.state.layout(), &[chat.to_owned()]);
        if let Some(pane) = open.first() {
            let commands = self.tabs.update(cx, |bar, _| bar.pane_drop(pane, at));
            return self.apply_from_strip(&commands, cx);
        }
        let TabDrop::Merge(tab) = at else {
            return;
        };
        let Some(placement) = after_last_pane(self.state.layout(), tab) else {
            return;
        };
        self.state.open_chat_at(chat, (tab, placement));
        self.show_space_reached(tab);
        self.refresh(cx);
    }

    fn refuses_merge(
        &mut self,
        chat: &str,
        at: TabDrop,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let TabDrop::Merge(tab) = at else {
            return false;
        };
        let dragged = self.data.chat_project(chat).unwrap_or_default();
        let target = space_of(self.state.layout(), tab).to_owned();
        self.refuses((&dragged, &target), cx)
    }

    pub(crate) fn drop_view(
        &mut self,
        tab: TabId,
        (onto, placement): (TabId, &Placement),
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.state.layout();
        let (dragged, target) = (space_of(layout, tab), space_of(layout, onto));
        let (dragged, target) = (dragged.to_owned(), target.to_owned());
        if !self.refuses((&dragged, &target), cx) {
            self.state.drop_tab(tab, (onto, placement.clone()));
        }
    }

    fn refuses(
        &mut self,
        (dragged, target): (&str, &str),
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let per_space = self.tab_scope() == TabScope::Project;
        let crossing = per_space && crosses(dragged, target);
        if crossing {
            let said = (ToastKind::Error, OTHER_SPACE.to_owned());
            self.show_notice(NoticeKey::Command, said, cx);
        }
        crossing
    }
}

fn after_last_pane(
    layout: &Layout,
    tab: TabId,
) -> Option<Placement> {
    let target = layout.tab(tab)?.pane_ids().pop()?;
    Some(Placement {
        target,
        edge: Edge::Right,
    })
}

fn space_of(
    layout: &Layout,
    tab: TabId,
) -> &str {
    layout.tab(tab).map_or("", layout::Tab::space)
}

fn crosses(
    dragged: &str,
    target: &str,
) -> bool {
    !dragged.is_empty() && !target.is_empty() && dragged != target
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::PaneId;

    use super::*;
    use crate::panes::kinds::core_panes::{chat_params, chat_type};
    use crate::shell::shell_view::test_support::{OTHER, list_tabs, listed, switch_to};
    use crate::shell::shell_view::tests::{Opened, SPACE, open_shell};
    use layoutview::LayoutEvent;

    fn open_chats(
        opened: &mut Opened,
        chats: &[&str],
    ) {
        let views: Vec<_> = chats
            .iter()
            .map(|chat| {
                (
                    chat_type().expect("type"),
                    chat_params(chat).expect("params"),
                )
            })
            .collect();
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_views(&mut shell.state, views);
            shell.refresh(cx);
        });
    }

    fn open_views(
        state: &mut crate::shell::shell_state::ShellState,
        views: Vec<(protocol::PaneTypeId, protocol::Params)>,
    ) {
        for (type_id, params) in views {
            state.open_view(type_id, params);
        }
    }

    fn tab_of(
        opened: &mut Opened,
        chat: &str,
    ) -> TabId {
        opened.shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let pane = panes_showing(layout, &[chat.to_owned()]);
            let holds = |tab: &&layout::Tab| pane.first().is_some_and(|p| tab.pane(p).is_some());
            layout
                .tabs()
                .iter()
                .find(holds)
                .map(layout::Tab::id)
                .expect("a tab shows the chat")
        })
    }

    fn tabs(opened: &mut Opened) -> Vec<Vec<PaneId>> {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell
                .state
                .layout()
                .tabs()
                .iter()
                .map(layout::Tab::pane_ids)
                .collect()
        })
    }

    fn drop_row(
        opened: &mut Opened,
        chat: &str,
        at: TabDrop,
    ) {
        let bar = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.tabs.clone());
        let event = viewtabs::Event::DropChat {
            chat: chat.to_owned(),
            at,
        };
        bar.update(&mut opened.window, |_, cx| cx.emit(event));
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_row_of_an_open_chat_dropped_on_a_tab_middle_moves_the_chat_into_that_tab(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        open_chats(&mut opened, &["t1", "t2"]);
        let (before, target) = (tabs(&mut opened).len(), tab_of(&mut opened, "t1"));
        drop_row(&mut opened, "t2", TabDrop::Merge(target));
        assert_eq!(tabs(&mut opened).len(), before - 1, "t2's own tab is gone");
        assert_eq!(tab_of(&mut opened, "t2"), target, "t2 joined t1's tab");
    }

    #[gpui::test]
    fn a_row_of_a_closed_chat_dropped_on_a_tab_middle_opens_it_in_that_tab(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        open_chats(&mut opened, &["t1"]);
        let (before, target) = (tabs(&mut opened).len(), tab_of(&mut opened, "t1"));
        drop_row(&mut opened, "t3", TabDrop::Merge(target));
        assert_eq!(tabs(&mut opened).len(), before, "no new tab");
        assert_eq!(tab_of(&mut opened, "t3"), target, "t3 opened beside t1");
    }

    #[gpui::test]
    fn a_row_of_an_open_chat_dropped_between_tabs_moves_its_tab_there(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        open_chats(&mut opened, &["t1", "t2"]);
        let moved = tab_of(&mut opened, "t2");
        drop_row(&mut opened, "t2", TabDrop::Reorder(0));
        let first = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.layout().tabs().first().map(layout::Tab::id)
        });
        assert_eq!(first, Some(moved), "t2's tab leads the strip");
    }

    fn add(
        id: u64,
        space: &str,
    ) -> layout::Command {
        layout::Command::AddTab {
            id: TabId(id),
            title: String::new(),
            space: layout::SpaceId::new(space),
        }
    }

    fn layout() -> Layout {
        let mut layout = Layout::default();
        for (id, space) in [(1, "p1"), (2, "p2"), (3, "p1"), (4, "")] {
            layout.apply(add(id, space)).unwrap();
        }
        layout
    }

    fn two_spaces(
        cx: &mut TestAppContext,
        scope: &str,
    ) -> Opened {
        let mut opened = listed(cx);
        opened.space.know(("t1", SPACE));
        opened.space.know(("t2", OTHER));
        list_tabs(&mut opened, scope);
        open_chats(&mut opened, &["t2"]);
        opened
    }

    const SCOPES: &[(&str, usize)] = &[("all", 1), ("project", 2)];

    #[gpui::test]
    fn another_space_s_tab_joins_the_one_on_screen_only_while_tabs_are_listed_together(
        cx: &mut TestAppContext
    ) {
        for (scope, left) in SCOPES {
            let mut opened = two_spaces(&mut *cx, scope);
            let (own, other) = (tab_of(&mut opened, "t1"), tab_of(&mut opened, "t2"));
            merge(&mut opened, other, own);
            assert_eq!(tabs(&mut opened).len(), *left, "{scope}");
        }
    }

    fn merge(
        opened: &mut Opened,
        tab: TabId,
        onto: TabId,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            let beside = after_last_pane(shell.state.layout(), onto).expect("a pane");
            shell.drop_view(tab, (onto, &beside), cx);
            shell.refresh(cx);
        });
    }

    fn detach(
        opened: &mut Opened,
        (chat, new_tab): (&str, TabId),
    ) {
        let (layout, pane) = opened.shell.read_with(&opened.window, |shell, _| {
            let panes = panes_showing(shell.state.layout(), &[chat.to_owned()]);
            (shell.layout.clone(), panes[0].clone())
        });
        let command = layout::Command::DetachPane {
            pane,
            new_tab,
            title: String::new(),
        };
        layout.update(&mut opened.window, |_, cx| {
            cx.emit(LayoutEvent::Apply(command));
        });
        opened.window.run_until_parked();
    }

    type OnScreen = (Option<String>, Option<(TabId, String)>);

    fn on_screen(opened: &mut Opened) -> OnScreen {
        opened.shell.read_with(&opened.window, |shell, _| {
            let chosen = shell.data.chosen_project();
            let space = chosen.as_deref().unwrap_or_default();
            let tab = shell.state.layout().showing(space);
            let held = tab.map(|tab| (tab.id(), tab.space().to_owned()));
            (chosen, held)
        })
    }

    #[gpui::test]
    fn a_split_made_in_another_space_s_tab_brings_that_tab_on_screen(cx: &mut TestAppContext) {
        for chat in ["t1", "t3"] {
            let mut opened = two_spaces(&mut *cx, "all");
            let other = tab_of(&mut opened, "t2");
            drop_row(&mut opened, chat, TabDrop::Merge(other));
            assert_eq!(tab_of(&mut opened, chat), other, "{chat}");
            let there = (Some(OTHER.to_owned()), Some((other, OTHER.to_owned())));
            assert_eq!(on_screen(&mut opened), there, "{chat}");
        }
    }

    #[gpui::test]
    fn a_visitor_pulled_out_gets_a_tab_of_its_own_space(cx: &mut TestAppContext) {
        let mut opened = two_spaces(cx, "all");
        let (own, other) = (tab_of(&mut opened, "t1"), tab_of(&mut opened, "t2"));
        merge(&mut opened, other, own);
        let new_tab = TabId(900);
        detach(&mut opened, ("t2", new_tab));
        let theirs = (Some(OTHER.to_owned()), Some((new_tab, OTHER.to_owned())));
        assert_eq!(on_screen(&mut opened), theirs);
        switch_to(&mut opened, SPACE);
        let ours = (Some(SPACE.to_owned()), Some((own, SPACE.to_owned())));
        assert_eq!(on_screen(&mut opened), ours, "left as it was");
    }

    #[test]
    fn a_drop_between_two_known_different_spaces_is_refused_even_without_chats() {
        let layout = layout();
        let cases = [
            ((1, 2), true),
            ((1, 3), false),
            ((4, 2), false),
            ((2, 4), false),
        ];
        for ((tab, onto), refused) in cases {
            let crossing = crosses(
                space_of(&layout, TabId(tab)),
                space_of(&layout, TabId(onto)),
            );
            assert_eq!(crossing, refused, "{tab} onto {onto}");
        }
    }
}
