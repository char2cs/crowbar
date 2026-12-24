use gpui::{
    App, Context, Entity, MouseButton, MouseDownEvent, MouseMoveEvent, MouseUpEvent, Pixels, Point,
    Window,
};
use layout::Command;
use ui::Motion;

use crate::gesture::DragSession;
use crate::gesture::Press;
use crate::gesture::Settle;
use crate::gesture::StripDrag;
use crate::strip::event::Event;
use crate::strip::strip_metrics::BODY_TOP;
use crate::tab_bar::TabBar;

pub(crate) fn follow_pointer(
    bar: &Entity<TabBar>,
    window: &mut Window,
    cx: &App,
) {
    let state = bar.read(cx);
    if state.press.is_none() && state.drag.is_none() {
        return;
    }
    let bar = bar.clone();
    window.on_mouse_event(move |event: &MouseMoveEvent, phase, window, cx| {
        phase
            .bubble()
            .then(|| bar.update(cx, |bar, cx| bar.moved(event, window, cx)));
    });
}

impl TabBar {
    pub(crate) fn pressed(
        &mut self,
        (index, member): (usize, Option<usize>),
        event: &MouseDownEvent,
        cx: &mut Context<'_, Self>,
    ) {
        if event.button == MouseButton::Middle {
            return self.close_unpinned(index, cx);
        }
        if event.button != MouseButton::Left {
            return;
        }
        self.press = Some(Press {
            index,
            member,
            origin: event.position,
        });
        cx.notify();
    }

    fn close_unpinned(
        &self,
        index: usize,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = self.tabs.get(index).filter(|tab| !tab.pinned) else {
            return;
        };
        cx.emit(Event::Apply(vec![Command::CloseTab { tab: tab.id }]));
    }

    pub(crate) fn moved(
        &mut self,
        event: &MouseMoveEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.pressed_button != Some(MouseButton::Left) {
            self.cancel_press(cx);
            return;
        }
        if self.drag.is_some() {
            self.drag_to(event.position, cx);
            return;
        }
        let Some(press) = self
            .press
            .filter(|press| press.has_moved_past_threshold(event.position))
        else {
            return;
        };
        self.begin_drag(press, event.position, cx);
    }

    pub(crate) fn released(
        &mut self,
        event: &MouseUpEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let press = self.press.take();
        self.incoming = None;
        self.gap = None;
        let Some(drag) = self.drag.take() else {
            self.activate(press, cx);
            return;
        };
        self.settle_into_slot(&drag, cx);
        cx.notify();
        if let Some(dropped) = dropped_out(&drag, event.position) {
            cx.emit(dropped);
            return;
        }
        if let Some(command) = drag.engine.drop() {
            cx.emit(Event::Apply(vec![command]));
        }
    }

    fn drag_to(
        &mut self,
        position: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = ((self.clock)(), Motion::of(cx));
        let x = self.content_x(position);
        let crossing = self.crossing(position);
        let moves = crossing.is_some() || self.moves_the_held_tab(position);
        let Some(drag) = &mut self.drag else {
            return;
        };
        let target = drag.engine.target();
        drag.aim(x);
        drag.follow(position, now, motion);
        if moves || drag.engine.target() != target {
            cx.notify();
        }
        if let Some(crossing) = crossing {
            cx.emit(crossing);
        }
    }

    fn crossing(
        &mut self,
        position: Point<Pixels>,
    ) -> Option<Event> {
        let outside = self.detaches(position);
        let drag = self.drag.as_mut()?;
        let tab = drag.engine.tab()?;
        if outside {
            drag.out = true;
            return Some(Event::DragOut { tab, position });
        }
        std::mem::take(&mut drag.out).then_some(Event::DragCancel)
    }

    fn activate(
        &mut self,
        press: Option<Press>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((tab, member)) =
            press.and_then(|press| Some((self.tabs.get(press.index)?, press.member)))
        else {
            return;
        };
        let activate = Command::ActivateTab { tab: tab.id };
        let focus = member
            .filter(|_| tab.members.len() > 1)
            .and_then(|member| tab.members.get(member))
            .map(|member| Command::FocusPane {
                pane: member.pane.clone(),
            });
        cx.emit(Event::Apply([activate].into_iter().chain(focus).collect()));
    }

    pub(crate) fn content_x(
        &self,
        position: Point<Pixels>,
    ) -> f32 {
        let scrolled = self.scroll.offset().x;
        f32::from(position.x - self.strip_left() - scrolled)
    }

    fn cancel_press(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let drag = self.drag.take();
        if self.press.take().is_some() || drag.is_some() {
            cx.notify();
        }
        if drag.is_some_and(|drag| drag.out) {
            cx.emit(Event::DragCancel);
        }
    }

    fn begin_drag(
        &mut self,
        press: Press,
        position: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let ids = self.tabs.iter().map(|tab| tab.id).collect();
        let spans = self.slot_spans();
        let x = self.content_x(press.origin);
        let among = self.reorder_range(press.index);
        let Some(engine) = StripDrag::begin(ids, spans, press.index, x) else {
            return;
        };
        let engine = engine.among(among);
        let grab_y = f32::from(press.origin.y - self.row.origin.y) - BODY_TOP;
        self.drag = Some(DragSession::new(engine, position, grab_y, self.tabs.len()));
        self.drag_to(position, cx);
        cx.notify();
    }

    fn settle_into_slot(
        &mut self,
        drag: &DragSession,
        cx: &Context<'_, Self>,
    ) {
        let Some(tab) = drag.engine.tab() else {
            return;
        };
        let slot = self
            .slot_spans()
            .get(drag.engine.target())
            .map_or(0.0, |span| span.x);
        let from = self.held_x(drag) - slot;
        self.settle = Some(Settle::new(tab, from, (self.clock)(), Motion::of(cx)));
    }
}

fn dropped_out(
    drag: &DragSession,
    position: Point<Pixels>,
) -> Option<Event> {
    let tab = drag.engine.tab().filter(|_| drag.out)?;
    Some(Event::DropOut { tab, position })
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};
    use layout::{Command, TabId};

    use crate::strip::event::Event;
    use crate::test_support::{Harness, open, pinned, view};

    fn tabs() -> Vec<crate::tab::TabView> {
        vec![view(1, &["a"]), view(2, &["b"]), view(3, &["c"])]
    }

    fn applied(events: &[Event]) -> Vec<Vec<Command>> {
        events
            .iter()
            .filter_map(|event| match event {
                Event::Apply(commands) => Some(commands.clone()),
                _ => None,
            })
            .collect()
    }

    #[gpui::test]
    fn clicking_a_tab_activates_it(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (cx, events) = (harness.cx, harness.events);
        cx.simulate_click(point(px(-3.0 + 240.0 + 120.0), px(21.0)), Modifiers::none());
        assert_eq!(
            applied(&events.borrow()),
            vec![vec![Command::ActivateTab { tab: TabId(2) }]],
            "tab two"
        );
    }

    #[gpui::test]
    fn clicking_a_member_of_a_joined_tab_focuses_that_member(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a", "b"]), view(2, &["c"])], 2);
        let (cx, events) = (harness.cx, harness.events);
        let member = cx.debug_bounds("tab-member-b").expect("member b");
        cx.simulate_click(member.center(), Modifiers::none());
        let pane = protocol::PaneId::new("b").expect("id");
        let expected = vec![
            Command::ActivateTab { tab: TabId(1) },
            Command::FocusPane { pane },
        ];
        assert_eq!(applied(&events.borrow()), vec![expected]);
    }

    #[gpui::test]
    fn dragging_a_tab_past_its_neighbour_reorders_on_release(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (cx, events) = (harness.cx, harness.events);
        let at = |x: f32| point(px(x), px(21.0));
        cx.simulate_mouse_down(at(-3.0 + 100.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(-3.0 + 160.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(-3.0 + 330.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_up(at(-3.0 + 330.0), MouseButton::Left, Modifiers::none());
        assert_eq!(
            applied(&events.borrow()),
            vec![vec![Command::MoveTab {
                tab: TabId(1),
                to_index: 1
            }]],
            "first tab moved to the second slot, and no activation"
        );
    }

    fn left_the_strip(events: &[Event]) -> Vec<Event> {
        events
            .iter()
            .filter(|event| !matches!(event, Event::Apply(_)))
            .cloned()
            .collect()
    }

    #[gpui::test]
    fn a_tab_dragged_onto_the_panes_is_handed_out_and_dropped_there(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (cx, events) = (harness.cx, harness.events);
        let none = Modifiers::none();
        let below = point(px(400.0), px(300.0));
        cx.simulate_mouse_down(point(px(370.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(390.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(below, MouseButton::Left, none);
        cx.simulate_mouse_up(below, MouseButton::Left, none);
        let tab = TabId(2);
        let expected = vec![
            Event::DragOut {
                tab,
                position: below,
            },
            Event::DropOut {
                tab,
                position: below,
            },
        ];
        assert_eq!(left_the_strip(&events.borrow()), expected);
        assert!(applied(&events.borrow()).is_empty(), "no reorder");
    }

    #[gpui::test]
    fn a_tab_dragged_onto_the_panes_stays_faded_in_its_own_slot(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let none = Modifiers::none();
        cx.simulate_mouse_down(point(px(128.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(150.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(600.0), px(300.0)), MouseButton::Left, none);
        let source = bar.read_with(cx, |bar, _| {
            let drag = bar.drag.as_ref()?;
            Some((drag.source_opacity(), drag.engine.target()))
        });
        assert_eq!(
            source,
            Some((0.4, 0)),
            "faded where it sat, with its neighbours back in place"
        );
    }

    #[gpui::test]
    fn a_tab_dragged_back_into_the_strip_cancels_its_drag_out(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (cx, events) = (harness.cx, harness.events);
        let none = Modifiers::none();
        let below = point(px(400.0), px(300.0));
        cx.simulate_mouse_down(point(px(370.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(390.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(below, MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(370.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(372.0), px(21.0)), MouseButton::Left, none);
        let expected = vec![
            Event::DragOut {
                tab: TabId(2),
                position: below,
            },
            Event::DragCancel,
        ];
        assert_eq!(left_the_strip(&events.borrow()), expected);
    }

    #[gpui::test]
    fn a_held_tab_comes_off_15px_beyond_the_row_and_seats_again_within_it(cx: &mut TestAppContext) {
        let cases = [
            ("below", (370.0, 58.0), (370.0, 59.0)),
            ("above", (370.0, -14.0), (370.0, -15.0)),
            ("before its start", (-14.0, 21.0), (-15.0, 21.0)),
        ];
        for (name, near, far) in cases {
            comes_off_and_seats(&mut cx.new_app(), (name, near, far));
        }
    }

    type Edge = (&'static str, (f32, f32), (f32, f32));

    fn comes_off_and_seats(
        cx: &mut TestAppContext,
        (name, near, far): Edge,
    ) {
        let Harness { cx, events, .. } = open(cx, tabs(), 1);
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let none = Modifiers::none();
        let grab = point(px(370.0), px(21.0));
        let slot = cx.debug_bounds("tab-slot-1").expect("slot");
        let held_by = grab - slot.origin - point(px(3.0), px(8.0));
        let [near, far] = [near, far].map(|(x, y)| point(px(x), px(y)));
        cx.simulate_mouse_down(grab, MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(390.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(near, MouseButton::Left, none);
        let seated = cx.debug_bounds("tab-ghost").expect("held").origin.y;
        assert_eq!(left_the_strip(&events.borrow()), Vec::new(), "{name} near");
        assert_eq!(seated, px(8.0), "{name}: on the row");
        cx.simulate_mouse_move(far, MouseButton::Left, none);
        let floating = cx.debug_bounds("tab-ghost").expect("carried").origin;
        assert_eq!(floating, far - held_by, "{name}: free under the hand");
        cx.simulate_mouse_move(near, MouseButton::Left, none);
        let back = cx.debug_bounds("tab-ghost").expect("seated").origin.y;
        assert_eq!(back, px(8.0), "{name}: seated again");
        let tab = TabId(2);
        let out = Event::DragOut { tab, position: far };
        let expected = vec![out, Event::DragCancel];
        assert_eq!(left_the_strip(&events.borrow()), expected, "{name}");
    }

    #[gpui::test]
    fn a_tab_let_go_just_below_the_row_is_still_reordered(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (cx, events) = (harness.cx, harness.events);
        let none = Modifiers::none();
        let below = point(px(330.0), px(55.0));
        cx.simulate_mouse_down(point(px(97.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(157.0), px(21.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(below, MouseButton::Left, none);
        cx.simulate_mouse_up(below, MouseButton::Left, none);
        let command = Command::MoveTab {
            tab: TabId(1),
            to_index: 1,
        };
        assert_eq!(events.borrow().as_slice(), &[Event::Apply(vec![command])]);
    }

    #[gpui::test]
    fn a_move_that_leaves_the_held_tab_where_it_is_redraws_nothing(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let none = Modifiers::none();
        let at = |x: f32, y: f32| point(px(x), px(y));
        cx.simulate_mouse_down(at(370.0, 21.0), MouseButton::Left, none);
        cx.simulate_mouse_move(at(390.0, 21.0), MouseButton::Left, none);
        cx.run_until_parked();
        let told = std::rc::Rc::new(std::cell::Cell::new(0));
        let count = std::rc::Rc::clone(&told);
        let _watch = cx.update(|_, cx| cx.observe(&bar, move |_, _| count.set(count.get() + 1)));
        for y in [24.0, 40.0, 5.0, 21.0] {
            cx.simulate_mouse_move(at(390.0, y), MouseButton::Left, none);
        }
        assert_eq!(told.get(), 0, "only up and down");
        cx.simulate_mouse_move(at(400.0, 21.0), MouseButton::Left, none);
        assert_eq!(told.get(), 1, "along the row");
    }

    #[gpui::test]
    fn a_move_up_or_down_after_the_strip_scrolled_still_makes_room(cx: &mut TestAppContext) {
        let many = (1..=12).map(|id| view(id, &["a"])).collect();
        let harness = open(cx, many, 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        cx.simulate_resize(gpui::size(px(600.0), px(400.0)));
        cx.run_until_parked();
        let none = Modifiers::none();
        let at = |x: f32, y: f32| point(px(x), px(y));
        cx.simulate_mouse_down(at(7.0, 21.0), MouseButton::Left, none);
        cx.simulate_mouse_move(at(280.0, 21.0), MouseButton::Left, none);
        bar.update(cx, |bar, cx| {
            bar.scroll.set_offset(at(-20.0, 0.0));
            cx.notify();
        });
        cx.run_until_parked();
        let told = std::rc::Rc::new(std::cell::Cell::new(0));
        let count = std::rc::Rc::clone(&told);
        let _watch = cx.update(|_, cx| cx.observe(&bar, move |_, _| count.set(count.get() + 1)));
        cx.simulate_mouse_move(at(280.0, 25.0), MouseButton::Left, none);
        assert!(told.get() > 0, "the target moved with the scroll");
    }

    #[gpui::test]
    fn releasing_a_drag_where_it_started_writes_nothing(cx: &mut TestAppContext) {
        let harness = open(cx, tabs(), 1);
        let (cx, events) = (harness.cx, harness.events);
        let at = |x: f32| point(px(x), px(21.0));
        cx.simulate_mouse_down(at(128.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(150.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(128.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_up(at(128.0), MouseButton::Left, Modifiers::none());
        assert!(
            applied(&events.borrow()).is_empty(),
            "no command for a no-op drop"
        );
    }

    fn dragged(
        cx: &mut TestAppContext,
        (from, to): (f32, f32),
    ) -> Vec<Vec<Command>> {
        let tabs = vec![
            pinned(1, &["a"]),
            pinned(2, &["b"]),
            view(3, &["c"]),
            view(4, &["d"]),
        ];
        let harness = open(cx, tabs, 1);
        let (cx, events) = (harness.cx, harness.events);
        let at = |x: f32| point(px(x), px(21.0));
        let none = Modifiers::none();
        cx.simulate_mouse_down(at(from), MouseButton::Left, none);
        cx.simulate_mouse_move(at(from + 20.0), MouseButton::Left, none);
        cx.simulate_mouse_move(at(to), MouseButton::Left, none);
        cx.simulate_mouse_up(at(to), MouseButton::Left, none);
        let events = events.borrow();
        applied(&events)
    }

    fn moved(
        tab: u64,
        to_index: usize,
    ) -> Vec<Vec<Command>> {
        let tab = TabId(tab);
        vec![vec![Command::MoveTab { tab, to_index }]]
    }

    #[gpui::test]
    fn a_drag_reorders_a_tab_only_among_the_tabs_pinned_as_it_is(cx: &mut TestAppContext) {
        let slot = |index: f32| -3.0 + index * 240.0 + 100.0;
        let cases = [
            (
                "pinned past the unpinned",
                (slot(0.0), slot(3.0)),
                moved(1, 1),
            ),
            ("the last pinned", (slot(1.0), slot(3.0)), Vec::new()),
            (
                "unpinned past the pinned",
                (slot(3.0), slot(0.0)),
                moved(4, 2),
            ),
            ("the first unpinned", (slot(2.0), slot(0.0)), Vec::new()),
        ];
        for (name, path, expected) in cases {
            assert_eq!(dragged(&mut cx.new_app(), path), expected, "{name}");
        }
    }
}
