use gpui::Context;
use layout::{Edge, Layout, Placement, TabId};
use ui::ToastKind;
use viewtabs::TabDrop;

use crate::panes::strip::ide::tab::tab_scope::TabScope;
use crate::panes::strip::tracking::focus::open_chats::panes_showing;
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice::notice_key::NoticeKey;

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
            return self.apply_listed(&commands, cx);
        }
        let reached = match at {
            TabDrop::Merge(tab) => self.open_chat_in(chat, tab),
            TabDrop::Reorder(gap) => self.open_chat_between(chat, gap, cx),
        };
        let Some(tab) = reached else {
            return;
        };
        self.show_space_reached(tab);
        self.refresh(cx);
    }

    fn open_chat_in(
        &mut self,
        chat: &str,
        tab: TabId,
    ) -> Option<TabId> {
        let placement = after_last_pane(self.state.layout(), tab)?;
        self.state.open_chat_at(chat, (tab, placement));
        Some(tab)
    }

    fn open_chat_between(
        &mut self,
        chat: &str,
        gap: usize,
        cx: &mut Context<'_, Self>,
    ) -> Option<TabId> {
        let dragged = self.data.chat_project(chat).unwrap_or_default();
        let target = self.state.space();
        if self.refuses((&dragged, &target), cx) {
            return None;
        }
        let listed: Vec<TabId> = self.tabs.read(cx).listed().collect();
        self.state.open_chat_between(chat, (&listed, gap))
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

mod mixed;

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::PaneId;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};

    use crate::shell::shell_view::test_support::{Opened, open_shell};

    pub(super) fn open_chats(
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

    pub(super) fn tab_of(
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

    pub(super) fn tabs(opened: &mut Opened) -> Vec<Vec<PaneId>> {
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

    pub(super) fn drop_row(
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

    pub(super) fn strip(opened: &mut Opened) -> Vec<TabId> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            let layout = shell.state.layout().tabs().iter().map(layout::Tab::id);
            let listed = shell.tabs.read(cx).listed().collect::<Vec<_>>();
            layout.filter(|tab| listed.contains(tab)).collect()
        })
    }

    #[gpui::test]
    fn a_row_of_a_closed_chat_dropped_between_tabs_opens_as_a_tab_there(cx: &mut TestAppContext) {
        for place in 0..=2 {
            let mut opened = open_shell(&mut *cx);
            open_chats(&mut opened, &["t2"]);
            let before = strip(&mut opened);
            assert_eq!(before.len(), 2, "two tabs to start with");
            drop_row(&mut opened, "t3", TabDrop::Reorder(place));
            let made = tab_of(&mut opened, "t3");
            let mut expected = before;
            expected.insert(place, made);
            assert_eq!(strip(&mut opened), expected, "place {place}");
        }
    }
}
