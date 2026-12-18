use super::*;

struct Rig<'a> {
    bar: Entity<TabBar>,
    cx: &'a mut VisualTestContext,
    now: Rc<Cell<Instant>>,
}

fn reorder(
    bar: &mut TabBar,
    (tab, to): (TabId, usize),
    cx: &mut Context<'_, TabBar>,
) {
    let mut tabs = bar.tabs.clone();
    let from = position(&tabs, tab).expect("the moved tab");
    let moved = tabs.remove(from);
    tabs.insert(to, moved);
    bar.set_tabs(tabs, bar.active, cx);
}

fn moved_by(event: &Event) -> Option<(TabId, usize)> {
    let Event::Apply(commands) = event else {
        return None;
    };
    let [Command::MoveTab { tab, to_index }] = commands.as_slice() else {
        return None;
    };
    Some((*tab, *to_index))
}

fn apply_move(
    bar: &Entity<TabBar>,
    event: &Event,
    cx: &mut App,
) {
    if let Some(to) = moved_by(event) {
        bar.update(cx, |bar, cx| reorder(bar, to, cx));
    }
}

fn follow_moves(
    bar: &Entity<TabBar>,
    cx: &mut App,
) {
    cx.subscribe(bar, |bar, event: &Event, cx| apply_move(&bar, event, cx))
        .detach();
}

impl<'a> Rig<'a> {
    fn open(
        cx: &'a mut TestAppContext,
        (state, active): (SidebarState, u64),
        width: f32,
    ) -> Self {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], active);
        let (bar, cx) = (harness.bar, harness.cx);
        let now = Rc::new(Cell::new(Instant::now()));
        let reading = Rc::clone(&now);
        bar.update(cx, |bar, _| bar.clock = Rc::new(move || reading.get()));
        cx.update(|_, cx| follow_moves(&bar, cx));
        cx.simulate_resize(size(px(width), px(400.0)));
        bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
        let mut rig = Self { bar, cx, now };
        rig.later(1000);
        rig
    }

    fn later(
        &mut self,
        millis: u64,
    ) {
        self.now.set(self.now.get() + Duration::from_millis(millis));
        self.bar.update(self.cx, |_, cx| cx.notify());
        self.cx.run_until_parked();
    }

    fn grab(
        &mut self,
        slot: &'static str,
    ) -> Hand {
        let slot = self.cx.debug_bounds(slot).expect(slot);
        let at = slot.center();
        let body = f32::from(slot.left()) + 3.0;
        self.cx
            .simulate_mouse_down(at, MouseButton::Left, Modifiers::none());
        Hand { at, body }
    }

    fn drag(
        &mut self,
        to: Point<Pixels>,
    ) {
        let none = Modifiers::none();
        self.cx.simulate_mouse_move(to, MouseButton::Left, none);
        self.cx.simulate_mouse_move(to, MouseButton::Left, none);
        self.cx.run_until_parked();
    }

    fn release(
        &mut self,
        at: Point<Pixels>,
    ) {
        self.cx
            .simulate_mouse_up(at, MouseButton::Left, Modifiers::none());
        self.cx.run_until_parked();
    }

    fn lose_the_button(&mut self) {
        let off = point(px(400.0), px(300.0));
        self.cx.simulate_mouse_move(off, None, Modifiers::none());
        self.cx.run_until_parked();
    }

    fn pane(&mut self) -> (f32, f32) {
        let (left, right) = self.bar.read_with(self.cx, TabBar::edge_merge);
        (hundredths(left), hundredths(right))
    }

    fn outline(&mut self) -> (f32, f32) {
        let drawn = self.cx.update(|window, _| outlines(window));
        let (from, to) = *drawn.last().expect("a joined outline");
        (hundredths(from), hundredths(to))
    }
}

#[derive(Clone, Copy)]
struct Hand {
    at: Point<Pixels>,
    body: f32,
}

impl Hand {
    fn holding_the_tab_at(
        self,
        left: f32,
    ) -> Point<Pixels> {
        self.at + point(px(left - self.body), px(0.0))
    }
}

fn hundredths(value: f32) -> f32 {
    (value * 100.0).round() / 100.0
}

fn outlines(window: &Window) -> Vec<(f32, f32)> {
    let (mut paints, mut curves, mut tiles) = (Vec::new(), Vec::new(), Vec::new());
    for path in &window.rendered_scene().paths {
        path.append_to(&mut paints, &mut curves, &mut tiles);
    }
    let scale = window.scale_factor();
    let seen = paints.iter().filter(|paint| !paint.color.is_transparent());
    seen.map(|paint| {
        let left = paint.bounds.origin.x.as_f32();
        let right = left + paint.bounds.size.width.as_f32();
        (left / scale, right / scale)
    })
    .collect()
}

#[gpui::test]
fn the_dragged_active_tab_and_the_corner_merge_as_the_hand_nears_the_left_edge(
    cx: &mut TestAppContext
) {
    let mut rig = Rig::open(cx, (SidebarState::Open, 2), ROOMY);
    let hand = rig.grab("tab-slot-1");
    let path = [
        (100.0, 0.0, 12.0),
        (6.0, 0.5, 6.0),
        (3.0, 0.75, 3.0),
        (0.0, 1.0, 0.0),
        (-40.0, 1.0, 0.0),
        (9.0, 0.25, 9.0),
        (100.0, 0.0, 12.0),
    ];
    for (left, merged, flare) in path {
        rig.drag(hand.holding_the_tab_at(left));
        assert_eq!(rig.pane(), (merged, 0.0), "the corner at {left}");
        assert_eq!(rig.outline().0, left.max(0.0) - flare, "drawn at {left}");
    }
}

#[gpui::test]
fn the_dragged_active_tab_merges_with_a_right_edge_it_can_reach(cx: &mut TestAppContext) {
    let width = TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP;
    let mut rig = Rig::open(cx, (SidebarState::OpenRight, 1), width);
    let hand = rig.grab("tab-slot-0");
    let flush = width - 234.0;
    for (short, merged, flare) in [(100.0, 0.0, 12.0), (6.0, 0.5, 6.0), (0.0, 1.0, 0.0)] {
        rig.drag(hand.holding_the_tab_at(flush - short));
        assert_eq!(rig.pane(), (0.0, merged), "the corner {short} short");
        assert_eq!(
            rig.outline().1,
            width - short + flare,
            "drawn {short} short"
        );
    }
    rig.release(hand.holding_the_tab_at(flush));
    assert_eq!(rig.pane(), (0.0, 1.0), "held where it was let go");
}

#[gpui::test]
fn letting_go_carries_on_from_where_the_hand_left_the_corner(cx: &mut TestAppContext) {
    let mut rig = Rig::open(cx, (SidebarState::Open, 2), ROOMY);
    let hand = rig.grab("tab-slot-1");
    rig.drag(hand.holding_the_tab_at(6.0));
    rig.release(hand.holding_the_tab_at(6.0));
    assert_eq!(rig.pane(), (0.5, 0.0), "no jump");
    assert_eq!(rig.outline(), (0.0, 252.0), "no jump");
    rig.later(60);
    let (on_the_way, _) = rig.pane();
    assert!(0.5 < on_the_way && on_the_way < 1.0, "{on_the_way}");
    rig.later(200);
    assert_eq!(rig.pane(), (1.0, 0.0), "settled");
    assert_eq!(rig.outline(), (0.0, 246.0), "one straight side");
}

#[gpui::test]
fn a_tab_held_at_the_edge_keeps_the_corner_while_the_hand_stays_near_the_row(
    cx: &mut TestAppContext
) {
    let mut rig = Rig::open(cx, (SidebarState::Open, 1), ROOMY);
    let hand = rig.grab("tab-slot-0");
    rig.drag(hand.at + point(px(40.0), px(0.0)));
    for down in [0.0, 20.0, 36.0, -30.0] {
        rig.drag(hand.at + point(px(-20.0), px(down)));
        assert_eq!(rig.pane(), (1.0, 0.0), "{down} off the grab");
        assert_eq!(rig.outline(), (0.0, 246.0), "{down} off the grab");
    }
    rig.release(hand.at + point(px(-20.0), px(20.0)));
    assert_eq!(rig.pane(), (1.0, 0.0), "no jump");
}

#[gpui::test]
fn a_cancelled_drag_puts_the_corner_back_with_the_tab(cx: &mut TestAppContext) {
    let first = (1, "tab-slot-0", (1.0, (0.0, 246.0)));
    let second = (2, "tab-slot-1", (0.0, (228.0, 486.0)));
    for (active, slot, (home, drawn)) in [first, second] {
        let mut app = cx.new_app();
        let mut rig = Rig::open(&mut app, (SidebarState::Open, active), ROOMY);
        let hand = rig.grab(slot);
        rig.drag(hand.holding_the_tab_at(100.0));
        rig.drag(hand.holding_the_tab_at(6.0));
        assert_eq!(rig.pane(), (0.5, 0.0), "held");
        rig.lose_the_button();
        rig.later(300);
        assert_eq!(rig.pane(), (home, 0.0), "tab {active} is home again");
        assert_eq!(rig.outline(), drawn, "tab {active}'s own outline");
    }
}

#[gpui::test]
fn off_the_strip_the_corner_follows_the_tab_left_in_its_slot(cx: &mut TestAppContext) {
    let mut rig = Rig::open(cx, (SidebarState::Open, 1), ROOMY);
    let hand = rig.grab("tab-slot-0");
    rig.drag(hand.holding_the_tab_at(100.0));
    let panes = point(px(400.0), px(300.0));
    rig.drag(panes);
    assert_eq!(rig.pane(), (0.0, 0.0), "no jump");
    rig.later(300);
    assert_eq!(rig.pane(), (1.0, 0.0), "flush as the faded tab is");
    let joined = rig.cx.update(|window, _| outlines(window));
    assert_eq!(joined, [(0.0, 246.0)], "the carried tab floats unjoined");
    rig.drag(hand.holding_the_tab_at(100.0));
    rig.later(300);
    assert_eq!(rig.pane(), (0.0, 0.0), "back in the hand");
    rig.drag(panes);
    rig.later(300);
    rig.release(panes);
    assert_eq!(rig.pane(), (1.0, 0.0), "dropped outside");
}

#[gpui::test]
fn the_corner_follows_the_active_tab_as_it_slides_out_of_another_s_way(cx: &mut TestAppContext) {
    let mut rig = Rig::open(cx, (SidebarState::Open, 1), ROOMY);
    let hand = rig.grab("tab-slot-1");
    rig.drag(hand.holding_the_tab_at(0.0));
    assert_eq!(rig.pane(), (1.0, 0.0), "not yet moved");
    rig.later(300);
    assert_eq!(rig.pane(), (0.0, 0.0), "slid away");
    rig.release(hand.holding_the_tab_at(0.0));
    assert_eq!(rig.pane(), (0.0, 0.0), "second now");
}

#[gpui::test]
fn a_tab_scrolled_into_view_by_choosing_it_still_eases_the_corner(cx: &mut TestAppContext) {
    let mut rig = Rig::open(cx, (SidebarState::Open, 1), 200.0);
    let tabs: Vec<_> = (1..=4).map(|id| view(id, &["a"])).collect();
    for (active, merged) in [(4, 0.0), (1, 1.0)] {
        let chosen = Some(TabId(active));
        rig.bar
            .update(rig.cx, |bar, cx| bar.set_tabs(tabs.clone(), chosen, cx));
        rig.later(0);
        let held = rig.pane().0;
        assert!((held - merged).abs() > 0.5, "not there at once: {held}");
        rig.later(300);
        assert_eq!(rig.pane(), (merged, 0.0), "tab {active}");
    }
}

#[gpui::test]
fn scrolling_and_resizing_move_the_corner_at_once(cx: &mut TestAppContext) {
    let width = TWO_TABS_FILL_A_RIGHT_SIDEBAR_STRIP;
    let mut rig = Rig::open(cx, (SidebarState::OpenRight, 2), ROOMY);
    rig.cx.simulate_resize(size(px(width), px(400.0)));
    rig.cx.run_until_parked();
    assert_eq!(rig.pane(), (0.0, 1.0), "resized");
    rig.cx.simulate_resize(size(px(ROOMY), px(400.0)));
    rig.cx.run_until_parked();
    assert_eq!(rig.pane(), (0.0, 0.0), "resized back");
    let mut app = rig.cx.new_app();
    let mut rig = Rig::open(&mut app, (SidebarState::Open, 1), ROOMY);
    let over_the_strip = point(px(100.0), px(21.0));
    rig.cx
        .simulate_mouse_move(over_the_strip, None, Modifiers::none());
    rig.cx.simulate_event(ScrollEvent {
        position: over_the_strip,
        delta: ScrollDelta::Pixels(point(px(30.0), px(0.0))),
        ..Default::default()
    });
    rig.cx.run_until_parked();
    assert_eq!(rig.pane(), (1.0, 0.0), "wheeled past the start");
    assert_eq!(rig.outline(), (0.0, 246.0), "as it is drawn");
}
