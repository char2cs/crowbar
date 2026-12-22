#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::super::space_drops::{after_last_pane, crosses, space_of};
    use crate::panes::strip::tracking::focus::open_chats::panes_showing;
    use crate::shell::shell_view::test_support::{drop_row, open_chats, strip, tab_of, tabs};
    use layout::{Layout, TabId};
    use viewtabs::TabDrop;

    use crate::shell::shell_view::test_support::{OTHER, list_tabs, listed, switch_to};
    use crate::shell::shell_view::test_support::{Opened, SPACE};
    use layoutview::LayoutEvent;

    #[gpui::test]
    fn a_place_between_tabs_counts_only_the_tabs_the_strip_lists(cx: &mut TestAppContext) {
        for place in 0..=1 {
            let mut opened = two_spaces(&mut *cx, "project");
            switch_to(&mut opened, OTHER);
            let before = strip(&mut opened);
            assert_eq!(before.len(), 1, "only the other space's tab");
            drop_row(&mut opened, "t5", TabDrop::Reorder(place));
            let mut expected = before;
            expected.insert(place, tab_of(&mut opened, "t5"));
            assert_eq!(strip(&mut opened), expected, "place {place}");
        }
    }

    #[gpui::test]
    fn another_space_s_closed_chat_opens_between_tabs_only_while_they_are_listed_together(
        cx: &mut TestAppContext
    ) {
        for (scope, made, shown) in [("all", 1, OTHER), ("project", 0, SPACE)] {
            let mut opened = with_their_closed_chat(&mut *cx, scope);
            let before = tabs(&mut opened).len();
            drop_row(&mut opened, "t7", TabDrop::Reorder(0));
            assert_eq!(tabs(&mut opened).len() - before, made, "{scope}");
            assert_eq!(on_screen(&mut opened).0.as_deref(), Some(shown), "{scope}");
        }
    }

    fn with_their_closed_chat(
        cx: &mut TestAppContext,
        scope: &str,
    ) -> Opened {
        let mut opened = listed(cx);
        opened.space.know(("t7", OTHER));
        list_tabs(&mut opened, scope);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_chat((OTHER, "t7"), "theirs");
        });
        opened
    }

    const MIXED: [(&str, &str); 5] = [
        ("t2", OTHER),
        ("t1", SPACE),
        ("t4", OTHER),
        ("t3", SPACE),
        ("t5", SPACE),
    ];

    fn mixed(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        for chat in MIXED {
            opened.space.know(chat);
        }
        list_tabs(&mut opened, "project");
        open_chats(&mut opened, &MIXED.map(|(chat, _)| chat));
        switch_to(&mut opened, SPACE);
        opened
    }

    fn from_the_strip(
        opened: &mut Opened,
        commands: Vec<layout::Command>,
    ) {
        let bar = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.tabs.clone());
        bar.update(&mut opened.window, |_, cx| {
            cx.emit(viewtabs::Event::Apply(commands));
        });
        opened.window.run_until_parked();
    }

    fn placed_at(
        mut order: Vec<TabId>,
        tab: TabId,
        to: usize,
    ) -> Vec<TabId> {
        order.retain(|held| *held != tab);
        order.insert(to, tab);
        order
    }

    #[gpui::test]
    fn a_tab_dragged_along_a_strip_of_one_space_lands_where_it_was_shown(cx: &mut TestAppContext) {
        for to_index in 0..3 {
            let mut opened = mixed(&mut *cx);
            let (shown, tab) = (strip(&mut opened), tab_of(&mut opened, "t3"));
            assert_eq!(shown.len(), 3, "only this space's tabs");
            from_the_strip(
                &mut opened,
                vec![layout::Command::MoveTab { tab, to_index }],
            );
            let expected = placed_at(shown, tab, to_index);
            assert_eq!(strip(&mut opened), expected, "to {to_index}");
        }
    }

    #[gpui::test]
    fn an_open_chat_s_row_dropped_between_tabs_of_one_space_moves_its_tab_there(
        cx: &mut TestAppContext
    ) {
        for gap in 0..=3 {
            let mut opened = mixed(&mut *cx);
            let (shown, tab) = (strip(&mut opened), tab_of(&mut opened, "t3"));
            let from = shown.iter().position(|held| *held == tab).expect("listed");
            drop_row(&mut opened, "t3", TabDrop::Reorder(gap));
            let expected = placed_at(shown, tab, gap - usize::from(gap > from));
            assert_eq!(strip(&mut opened), expected, "gap {gap}");
        }
    }

    #[gpui::test]
    fn a_chat_pulled_out_of_a_split_lands_between_the_tabs_of_its_space(cx: &mut TestAppContext) {
        for gap in 0..=2 {
            let mut opened = mixed(&mut *cx);
            let target = tab_of(&mut opened, "t1");
            drop_row(&mut opened, "t3", TabDrop::Merge(target));
            let shown = strip(&mut opened);
            drop_row(&mut opened, "t3", TabDrop::Reorder(gap));
            let made = tab_of(&mut opened, "t3");
            assert_ne!(made, target, "gap {gap}: a tab of its own");
            let mut expected = shown;
            expected.insert(gap, made);
            assert_eq!(strip(&mut opened), expected, "gap {gap}");
        }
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
