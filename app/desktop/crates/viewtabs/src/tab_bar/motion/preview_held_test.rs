use super::*;

struct Held<'a> {
    cx: &'a mut gpui::VisualTestContext,
    grab: gpui::Point<gpui::Pixels>,
    resting: Vec<String>,
}

fn geared(
    id: u64,
    panes: &[&str],
) -> crate::tab::TabView {
    let mut tab = view(id, panes);
    for member in &mut tab.members {
        member.kind = crate::tab::MemberKind::Settings;
    }
    tab
}

fn hold_the_first_of_two(cx: &mut TestAppContext) -> Held<'_> {
    let harness = open(cx, vec![geared(1, &["a"]), geared(2, &["b"])], 1);
    let cx = harness.cx;
    cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    cx.run_until_parked();
    let slot = cx.debug_bounds("tab-slot-0").expect("slot");
    let resting = marks_in(cx, body_of(slot));
    let grab = slot.center();
    cx.simulate_mouse_down(grab, MouseButton::Left, Modifiers::none());
    Held { cx, grab, resting }
}

impl Held<'_> {
    fn move_by(
        &mut self,
        x: f32,
        y: f32,
    ) {
        let to = self.grab + point(px(x), px(y));
        let none = Modifiers::none();
        self.cx.simulate_mouse_move(to, MouseButton::Left, none);
        self.cx.simulate_mouse_move(to, MouseButton::Left, none);
        self.cx.run_until_parked();
    }

    fn ghost(&mut self) -> gpui::Bounds<gpui::Pixels> {
        self.cx.debug_bounds("tab-ghost").expect("the held tab")
    }
}

#[gpui::test]
fn nothing_of_a_neighbour_shows_through_the_held_tab(cx: &mut TestAppContext) {
    let mut held = hold_the_first_of_two(cx);
    assert_eq!(held.resting.len(), 2, "its icon and its close");
    for x in [100.0, 200.0, 240.0] {
        held.move_by(x, 0.0);
        let ghost = held.ghost();
        assert_eq!(marks_in(held.cx, ghost), held.resting, "held {x} along");
    }
}

#[gpui::test]
fn the_part_of_a_neighbour_the_held_tab_does_not_cover_stays(cx: &mut TestAppContext) {
    let mut held = hold_the_first_of_two(cx);
    let second = held.cx.debug_bounds("tab-slot-1").expect("slot");
    let whole = marks_in(held.cx, body_of(second));
    held.move_by(10.0, 0.0);
    assert_eq!(marks_in(held.cx, body_of(second)), whole, "clear of it");
}

#[gpui::test]
fn a_tab_gliding_into_its_slot_shows_nothing_of_the_neighbour_under_it(cx: &mut TestAppContext) {
    let harness = open(cx, vec![geared(1, &["a"]), geared(2, &["b"])], 1);
    let (bar, cx) = (harness.bar, harness.cx);
    cx.run_until_parked();
    let slot = cx.debug_bounds("tab-slot-0").expect("slot");
    let resting = marks_in(cx, body_of(slot));
    let frozen = std::time::Instant::now();
    bar.update(cx, |bar, _| bar.clock = std::rc::Rc::new(move || frozen));
    let none = Modifiers::none();
    let to = slot.center() + point(px(100.0), px(0.0));
    cx.simulate_mouse_down(slot.center(), MouseButton::Left, none);
    cx.simulate_mouse_move(to, MouseButton::Left, none);
    cx.simulate_mouse_move(to, MouseButton::Left, none);
    cx.simulate_mouse_up(to, MouseButton::Left, none);
    cx.run_until_parked();
    let gliding = gpui::Bounds::new(
        body_of(slot).origin + point(px(100.0), px(0.0)),
        body_of(slot).size,
    );
    assert_eq!(marks_in(cx, gliding), resting);
}

#[gpui::test]
fn nothing_shows_through_a_chat_held_over_the_tabs_before_they_make_room(cx: &mut TestAppContext) {
    let harness = open(cx, vec![view(1, &["a"]), view(2, &["b", "c"])], 1);
    let (bar, cx) = (harness.bar, harness.cx);
    cx.simulate_resize(size(px(611.0), px(400.0)));
    cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    cx.run_until_parked();
    let held = gpui::Bounds::new(point(px(153.0), px(8.0)), size(px(194.0), px(30.0)));
    assert!(!marks_in(cx, held).is_empty(), "tab one's close is there");
    let subject = layout::DragSubject::Pane(PaneId::new("c").expect("id"));
    let over_tab_two = (point(px(247.0), px(21.0)), Some(&subject));
    let start = std::time::Instant::now();
    bar.update(cx, |bar, cx| {
        bar.clock = std::rc::Rc::new(move || start);
        bar.hover_at(over_tab_two, cx);
        let settled = start + std::time::Duration::from_secs(1);
        bar.clock = std::rc::Rc::new(move || settled);
    });
    cx.run_until_parked();
    assert_eq!(marks_in(cx, held), Vec::<String>::new());
}

#[gpui::test]
fn a_tab_held_in_the_strip_leaves_the_panes_as_they_are(cx: &mut TestAppContext) {
    let mut held = hold_the_first_of_two(cx);
    held.move_by(100.0, 0.0);
    let cover = held.cx.update(|window, cx| ui::Cover::of(window, cx));
    let told = std::rc::Rc::new(std::cell::Cell::new(0));
    let count = std::rc::Rc::clone(&told);
    let bump = move |_, _: &mut gpui::App| count.set(count.get() + 1);
    let _watch = held.cx.update(|_, cx| cx.observe(&cover, bump));
    for x in [120.0, 160.0, 200.0] {
        held.move_by(x, 0.0);
        let covered = ui::testing::covered(held.cx);
        assert_eq!(covered, (false, Vec::new()), "no web view is cut at {x}");
    }
    assert_eq!(told.get(), 0, "the panes hear nothing of a move");
    held.move_by(100.0, 300.0);
    assert!(ui::testing::covered(held.cx).0, "carried onto the panes");
}

#[gpui::test]
fn a_held_tab_moves_only_along_the_row_while_the_hand_is_near_it(cx: &mut TestAppContext) {
    let mut held = hold_the_first_of_two(cx);
    let slot = held.cx.debug_bounds("tab-slot-0").expect("slot");
    for y in [-36.0, -12.0, 20.0, 36.0] {
        held.move_by(100.0, y);
        let along = body_of(slot).origin + point(px(100.0), px(0.0));
        assert_eq!(held.ghost().origin, along, "{y} off the grab");
    }
}

fn painted_paths(window: &mut Window) -> Vec<f32> {
    let (mut paints, mut curves, mut tiles) = (Vec::new(), Vec::new(), Vec::new());
    let paths = window.rendered_scene().paths.iter();
    paths.for_each(|path| path.append_to(&mut paints, &mut curves, &mut tiles));
    let seen = paints
        .iter()
        .filter(|paint| paint.color.as_solid().is_some_and(|fill| fill.a > 0.0));
    let bottoms = seen.map(|paint| logical(window, paint.bounds.bottom()).round());
    bottoms.collect()
}

#[gpui::test]
fn a_held_tab_reaches_the_pane_and_no_further_as_the_hand_wanders(cx: &mut TestAppContext) {
    let mut held = hold_the_first_of_two(cx);
    for y in [0.0, -12.0, 12.0, 20.0] {
        held.move_by(60.0, y);
        let ghost = held.ghost();
        let bottoms = held.cx.update(|window, _| painted_paths(window));
        assert_eq!(bottoms, [44.0], "{y} off, at {ghost:?}");
        let grounds = grounds_within(held.cx, "tab-ghost");
        assert_eq!(grounds, Vec::new(), "nothing laid under it, {y} off");
    }
}

fn paths_across(
    window: &mut Window,
    area: gpui::Bounds<gpui::Pixels>,
) -> usize {
    let top = f32::from(area.top());
    let bottoms = painted_paths(window).into_iter();
    bottoms.filter(|bottom| *bottom > top).count()
}

type Shape = (Vec<[f32; 4]>, Vec<gpui::Size<gpui::Pixels>>);

fn rounding(
    window: &Window,
    radii: gpui::Corners<gpui::ScaledPixels>,
) -> [f32; 4] {
    let corners = [
        radii.top_left,
        radii.top_right,
        radii.bottom_left,
        radii.bottom_right,
    ];
    corners.map(|radius| logical(window, radius))
}

fn shape_of(
    window: &mut Window,
    ground: gpui::Hsla,
) -> Shape {
    let quads = window.painted_quads().into_iter();
    let bodies = quads.filter(|quad| {
        let filled = quad.background.as_solid().is_some_and(|fill| fill.a > 0.0);
        let tall = logical(window, quad.bounds.size.height) >= BODY_HEIGHT;
        let curved = rounding(window, quad.corner_radii).iter().any(|r| *r > 0.0);
        filled && tall && curved
    });
    let bodies: Vec<_> = bodies.collect();
    let corners = bodies
        .iter()
        .map(|quad| rounding(window, quad.corner_radii));
    let corners = corners.collect();
    let grounds = bodies
        .iter()
        .filter(|quad| quad.background.as_solid() == Some(ground));
    let sized = grounds.map(|quad| {
        let width = px(logical(window, quad.bounds.size.width));
        size(width, px(logical(window, quad.bounds.size.height)))
    });
    let mut grounds: Vec<_> = sized.collect();
    grounds.dedup();
    (corners, grounds)
}

pub(super) fn assert_floats(
    cx: &mut gpui::VisualTestContext,
    selector: &'static str,
) {
    let body = cx.debug_bounds(selector).expect(selector);
    let outlines = cx.update(|window, _| paths_across(window, body));
    assert_eq!(outlines, 0, "no flares, nothing merged");
    let (corners, grounds) = cx.update(|window, cx| {
        let chrome = ui::Theme::of(cx).palette(ui::Surface::Chrome);
        shape_of(window, chrome.sidebar_solid())
    });
    assert!(!corners.is_empty(), "a body is painted");
    let rounded = f32::from(ui::radius::LG);
    let mut radii = corners.iter().flatten();
    let closed = radii.all(|radius| (radius - rounded).abs() < f32::EPSILON);
    assert!(closed, "{corners:?}");
    assert_eq!(grounds, [body.size], "opaque, and no wider than the tab");
}
