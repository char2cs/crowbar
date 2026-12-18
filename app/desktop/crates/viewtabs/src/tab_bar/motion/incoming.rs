use gpui::{Context, DragMoveEvent, Pixels, Point, Window};
use layout::{Command, DragSubject};
use protocol::PaneId;
use ui::{DraggedRow, Motion};

use crate::strip_facts::event::Event;
use crate::gesture::IncomingDrop;
use crate::gesture::TabDrop;
use crate::tab::MemberView;
use crate::tab_bar::TabBar;

impl TabBar {
    pub(crate) fn drag_over(
        &mut self,
        event: &DragMoveEvent<DragSubject>,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let subject = event.drag(cx).clone();
        self.hover_at((event.event.position, Some(&subject)), cx);
    }

    pub(crate) fn row_over(
        &mut self,
        event: &DragMoveEvent<DraggedRow>,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.drag(cx).chat.is_some() {
            self.hover_at((event.event.position, None), cx);
        }
    }

    pub(crate) fn row_dropped(
        &mut self,
        row: &DraggedRow,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let incoming = self.incoming.take();
        cx.notify();
        let (Some(incoming), Some(chat)) = (incoming, row.chat.as_deref()) else {
            return;
        };
        cx.emit(Event::DropChat {
            chat: chat.to_owned(),
            at: incoming.drop,
        });
    }

    pub fn pane_drop(
        &mut self,
        pane: &PaneId,
        at: TabDrop,
    ) -> Vec<Command> {
        let subject = DragSubject::Pane(pane.clone());
        let new_tab = self.allocate_tab(self.ghost_title(&subject));
        at.commands(&subject, new_tab, &self.tabs)
    }

    pub(crate) fn hover_at(
        &mut self,
        (position, subject): (Point<Pixels>, Option<&DragSubject>),
        cx: &mut Context<'_, Self>,
    ) {
        if subject
            .and_then(|subject| self.member_of(subject))
            .is_some()
        {
            self.hold_gap(position, cx);
            return;
        }
        let hovering = self.row.contains(&position);
        let drop = hovering.then(|| self.drop_at(position)).flatten();
        let Some(drop) = drop else {
            self.incoming = None;
            cx.notify();
            return;
        };
        let line = self.line_x(drop);
        let (now, motion) = ((self.clock)(), Motion::of(cx));
        match &mut self.incoming {
            Some(incoming) => incoming.move_to(drop, line, (now, motion)),
            None => self.incoming = Some(IncomingDrop::new(drop, line)),
        }
        cx.notify();
    }

    pub(crate) fn dropped(
        &mut self,
        subject: &DragSubject,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let held = self.take_held();
        let marked = self.incoming.take().map(|incoming| incoming.drop);
        let Some(drop) = held.map(|(to, _)| TabDrop::Reorder(to)).or(marked) else {
            return;
        };
        let title = self.ghost_title(subject);
        let new_tab = self.allocate_tab(title);
        let commands = drop.commands(subject, new_tab, &self.tabs);
        if let Some(held) = held {
            self.settle_held(held, &commands, cx);
        }
        cx.notify();
        if !commands.is_empty() {
            cx.emit(Event::Apply(commands));
        }
    }

    fn drop_at(
        &self,
        position: Point<Pixels>,
    ) -> Option<TabDrop> {
        let (x, spans) = (self.content_x(position), self.slot_spans());
        let ids: Vec<_> = self.tabs.iter().map(|tab| tab.id).collect();
        let drop = TabDrop::at(x, &spans, &ids)?;
        Some(drop.no_earlier_than(self.pinned_count()))
    }

    fn member_of(
        &self,
        subject: &DragSubject,
    ) -> Option<&MemberView> {
        let DragSubject::Pane(pane) = subject else {
            return None;
        };
        self.member(pane)
    }

    fn line_x(
        &self,
        drop: TabDrop,
    ) -> f32 {
        let spans = self.slot_spans();
        let index = match drop {
            TabDrop::Reorder(index) => index,
            TabDrop::Merge(tab) => crate::tab_bar::position(&self.tabs, tab).unwrap_or(0),
        };
        spans.get(index).map_or_else(
            || spans.last().map_or(0.0, |span| span.end()),
            |span| span.x,
        )
    }

    fn ghost_title(
        &self,
        subject: &DragSubject,
    ) -> String {
        self.member_of(subject)
            .map_or_else(String::new, |member| member.label.to_string())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::{Command, DragSubject, TabId};
    use protocol::PaneId;

    use crate::strip_facts::event::Event;
    use crate::gesture::IncomingDrop;
    use crate::gesture::TabDrop;
    use crate::test_support::{ROW_SOURCE_Y, open, open_under_row_source, pinned, view};

    #[gpui::test]
    fn dropping_a_pane_on_a_tab_asks_to_merge_it(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b", "c"])], 1);
        let (bar, cx, events) = (harness.bar, harness.cx, harness.events);
        bar.update(cx, |bar, _| {
            bar.incoming = Some(IncomingDrop::new(TabDrop::Merge(TabId(1)), 0.0));
        });
        let subject = DragSubject::Pane(PaneId::new("c").expect("id"));
        bar.update_in(cx, |bar, window, cx| bar.dropped(&subject, window, cx));
        let seen = events.borrow();
        let expected = Command::MovePaneToTab {
            pane: PaneId::new("c").expect("id"),
            to: TabId(1),
            placement: None,
        };
        assert_eq!(
            seen.as_slice(),
            &[Event::Apply(vec![expected])],
            "merge command"
        );
        bar.read_with(cx, |bar, _| {
            assert!(bar.incoming.is_none(), "marker consumed");
        });
    }

    #[gpui::test]
    fn a_chat_of_a_view_dropped_in_its_gap_takes_it_and_glides_in_from_where_it_was_held(
        cx: &mut TestAppContext
    ) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b", "c"])], 1);
        let (bar, cx, events) = (harness.bar, harness.cx, harness.events);
        cx.simulate_resize(gpui::size(gpui::px(611.0), gpui::px(400.0)));
        cx.run_until_parked();
        let subject = DragSubject::Pane(PaneId::new("c").expect("id"));
        let over_tab_two = gpui::point(gpui::px(-3.0 + 250.0), gpui::px(35.0));
        let frozen = std::time::Instant::now();
        bar.update(cx, |bar, cx| {
            bar.clock = std::rc::Rc::new(move || frozen);
            bar.hover_at((over_tab_two, Some(&subject)), cx);
        });
        bar.update_in(cx, |bar, window, cx| bar.dropped(&subject, window, cx));
        let expected = vec![
            Command::DetachPane {
                pane: PaneId::new("c").expect("id"),
                new_tab: TabId(50),
                title: "c".into(),
            },
            Command::MoveTab {
                tab: TabId(50),
                to_index: 1,
            },
        ];
        assert_eq!(events.borrow().as_slice(), &[Event::Apply(expected)]);
        let settle = bar.read_with(cx, |bar, cx| {
            let settle = bar.settle.as_ref()?;
            Some((settle.tab, settle.offset((bar.clock)(), ui::Motion::of(cx))))
        });
        let (tab, from) = settle.expect("the new tab settles");
        assert_eq!(tab, TabId(50), "the new tab");
        assert_eq!(from, 153.0 - 203.0, "from the ghost");
    }

    fn chat_row_dropped_at(
        x: f32,
        cx: &mut TestAppContext,
    ) -> Vec<Event> {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        chat_row_dropped_over(tabs, x, cx)
    }

    fn chat_row_dropped_over(
        tabs: Vec<crate::tab::TabView>,
        x: f32,
        cx: &mut TestAppContext,
    ) -> Vec<Event> {
        let harness = open_under_row_source(cx, tabs, 1);
        let (cx, events) = (harness.cx, harness.events);
        let none = gpui::Modifiers::none();
        let (source, over) = (
            gpui::point(gpui::px(4.0), gpui::px(ROW_SOURCE_Y + 4.0)),
            gpui::point(gpui::px(x), gpui::px(21.0)),
        );
        cx.simulate_mouse_down(source, gpui::MouseButton::Left, none);
        cx.simulate_mouse_move(over, gpui::MouseButton::Left, none);
        cx.simulate_mouse_move(over, gpui::MouseButton::Left, none);
        cx.simulate_mouse_up(over, gpui::MouseButton::Left, none);
        events.borrow().clone()
    }

    #[gpui::test]
    fn a_chat_row_dropped_on_a_tab_middle_asks_to_join_that_tab(cx: &mut TestAppContext) {
        let expected = Event::DropChat {
            chat: "t9".into(),
            at: TabDrop::Merge(TabId(1)),
        };
        assert_eq!(
            chat_row_dropped_at(-3.0 + 120.0, cx),
            vec![expected],
            "joins tab one"
        );
    }

    #[gpui::test]
    fn a_chat_row_dropped_on_a_tab_edge_asks_to_move_beside_it(cx: &mut TestAppContext) {
        let expected = Event::DropChat {
            chat: "t9".into(),
            at: TabDrop::Reorder(1),
        };
        assert_eq!(
            chat_row_dropped_at(-3.0 + 240.0 + 20.0, cx),
            vec![expected],
            "before tab two"
        );
    }

    #[gpui::test]
    fn a_chat_row_dropped_ahead_of_a_pinned_tab_lands_after_the_pinned(cx: &mut TestAppContext) {
        let tabs = vec![pinned(1, &["a"]), view(2, &["b"])];
        let expected = Event::DropChat {
            chat: "t9".into(),
            at: TabDrop::Reorder(1),
        };
        assert_eq!(chat_row_dropped_over(tabs, 10.0, cx), vec![expected]);
    }
}
