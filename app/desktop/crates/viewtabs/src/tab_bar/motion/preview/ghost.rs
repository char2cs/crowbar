use std::time::Instant;

use gpui::{
    AnyElement, InteractiveElement as _, IntoElement as _, ParentElement as _, Pixels, Point,
    Styled as _, div, px,
};
use ui::{Float, Motion, Portal, layer};

use super::carried;
use crate::gesture::DragSession;
use crate::strip::span::Span;
use crate::strip::strip_metrics::{BODY_INSET, body_width, slot_width};
use crate::tab::TabShell;
use crate::tab_bar::TabBar;

const GHOST: &str = "tab-ghost";

impl TabBar {
    pub(crate) fn ghost(
        &self,
        at: (Instant, Motion),
    ) -> Option<AnyElement> {
        let drag = self.drag.as_ref()?;
        let tab = self
            .tabs
            .iter()
            .find(|tab| Some(tab.id) == drag.engine.tab())?;
        let (body, top) = self.held_body(drag);
        let (members, look) = (tab.members.clone(), self.resting_look(tab.id));
        let pinned = tab.pinned;
        let merged = (!drag.out).then(|| self.merge_of(tab.id, at));
        let (ground, depth) = (drag.ground(), drag.depth());
        let place = (body.x, top);
        let build = move || {
            let mut shell = carried(GHOST, members.clone(), (look, body.width)).lifted(ground);
            shell.merged = merged.unwrap_or_default();
            shell.depth = depth;
            shell.pinned = pinned;
            placed(shell, place)
        };
        let ghost = floated_once_out(drag, build);
        Some(div().absolute().inset_0().child(ghost).into_any_element())
    }

    pub(crate) fn held_body(
        &self,
        drag: &DragSession,
    ) -> (Span, f32) {
        let strip = f32::from(self.strip_left() - self.row.origin.x);
        let pointer_y = f32::from(drag.pointer.y - self.row.origin.y);
        let (x, top) = drag.place((self.content_x(drag.pointer), pointer_y));
        let body = Span {
            x: x + f32::from(self.scroll.offset().x) + strip + BODY_INSET,
            width: body_width(slot_width(self.tabs.len(), self.strip_width())),
        };
        (body, top)
    }

    pub(crate) fn held_x(
        &self,
        drag: &DragSession,
    ) -> f32 {
        drag.engine.ghost_x(self.content_x(drag.pointer))
    }

    pub(crate) fn moves_the_held_tab(
        &self,
        to: Point<Pixels>,
    ) -> bool {
        let Some(drag) = &self.drag else {
            return false;
        };
        let along = drag.engine.ghost_x(self.content_x(to)) - self.held_x(drag);
        along.abs() > f32::EPSILON || self.edge_step(to).abs() > f32::EPSILON
    }
}

fn floated_once_out(
    drag: &DragSession,
    build: impl Fn() -> gpui::Div + 'static,
) -> AnyElement {
    if !drag.out {
        return build().into_any_element();
    }
    Portal::here(GHOST, move |_, _| build())
        .priority(layer::TOOLTIP)
        .float(Float::Drag)
        .into_any_element()
}

fn placed(
    shell: TabShell,
    (left, top): (f32, f32),
) -> gpui::Div {
    div()
        .debug_selector(|| GHOST.into())
        .absolute()
        .left(px(left))
        .top(px(top))
        .child(shell)
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, MouseButton, TestAppContext, Window, point, px, size};
    use protocol::PaneId;

    use super::super::test_support::{assert_floats, grounds_within, logical, painted_paths};
    use crate::strip::strip_metrics::BODY_HEIGHT;
    use crate::test_support::{open, open_floating, pinned, view};

    type Paint = (Option<gpui::Hsla>, gpui::Hsla);

    type Seen = (gpui::Point<gpui::Pixels>, f32);

    struct Held<'a> {
        cx: &'a mut gpui::VisualTestContext,
        grab: gpui::Point<gpui::Pixels>,
        resting: Vec<String>,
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
    fn a_tab_dragged_out_of_the_strip_is_drawn_in_the_window_and_hides_the_web_views(
        cx: &mut TestAppContext
    ) {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        let mut floating = open_floating(cx, tabs, 1);
        let window = &mut floating.window;
        let none = Modifiers::none();
        window.simulate_mouse_down(point(px(128.0), px(21.0)), MouseButton::Left, none);
        window.simulate_mouse_move(point(px(150.0), px(21.0)), MouseButton::Left, none);
        window.simulate_mouse_move(point(px(400.0), px(300.0)), MouseButton::Left, none);
        window.run_until_parked();
        assert!(window.debug_bounds("tab-ghost").is_some(), "in the window");
        assert!(ui::testing::covered(window).0, "every web view is hidden");
    }

    #[gpui::test]
    fn a_pinned_tab_held_by_the_pointer_keeps_its_pin(cx: &mut TestAppContext) {
        let tabs = vec![pinned(1, &["a"]), view(2, &["b"])];
        let mut floating = open_floating(cx, tabs, 2);
        let window = &mut floating.window;
        let none = Modifiers::none();
        window.simulate_mouse_down(point(px(128.0), px(21.0)), MouseButton::Left, none);
        window.simulate_mouse_move(point(px(150.0), px(21.0)), MouseButton::Left, none);
        window.simulate_mouse_move(point(px(400.0), px(300.0)), MouseButton::Left, none);
        window.run_until_parked();
        let ghost = window.debug_bounds("tab-ghost").expect("a ghost");
        let pin = window.debug_bounds("tab-pin").expect("a pin");
        assert!(ghost.contains(&pin.center()), "{pin:?} in {ghost:?}");
    }

    fn painted_within(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) -> Vec<Paint> {
        let area = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, _| paints_in(window, area))
    }

    fn paints_in(
        window: &mut Window,
        area: gpui::Bounds<gpui::Pixels>,
    ) -> Vec<Paint> {
        let scale = window.scale_factor();
        let logical = |value: gpui::ScaledPixels| value.as_f32() / scale;
        let across = f32::from(area.left())..f32::from(area.right());
        let quads = window.painted_quads().into_iter();
        let bodies = quads.filter(|quad| {
            let tall = logical(quad.bounds.size.height) - BODY_HEIGHT;
            tall.abs() < 0.5 && across.contains(&logical(quad.bounds.origin.x))
        });
        let paints = bodies.map(|quad| (quad.background.as_solid(), quad.border_color));
        let mut paints: Vec<Paint> = paints.collect();
        paints.dedup();
        paints
    }

    fn dragged_to(
        cx: &mut TestAppContext,
        to: gpui::Point<gpui::Pixels>,
    ) -> Vec<gpui::Hsla> {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let cx = harness.cx;
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let grab = cx.debug_bounds("tab-slot-1").expect("slot").center();
        let none = Modifiers::none();
        cx.simulate_mouse_down(grab, MouseButton::Left, none);
        cx.simulate_mouse_move(grab + point(px(8.0), px(0.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(to, MouseButton::Left, none);
        cx.run_until_parked();
        grounds_within(cx, "tab-ghost")
    }

    #[gpui::test]
    fn a_tab_carried_off_the_strip_stands_on_the_colour_its_ink_was_chosen_against(
        cx: &mut TestAppContext
    ) {
        let level = dragged_to(cx, point(px(300.0), px(21.0)));
        assert_eq!(level, Vec::new(), "on the strip it is the strip's tab");
        let away = dragged_to(cx, point(px(300.0), px(300.0)));
        assert_eq!(away.len(), 1, "over the panes: {away:?}");
        assert!((away[0].a - 1.0).abs() < f32::EPSILON, "opaque: {away:?}");
    }

    #[gpui::test]
    fn the_dragged_tab_is_painted_as_the_tab_in_the_strip(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let cx = harness.cx;
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let grab = cx.debug_bounds("tab-slot-1").expect("slot").center();
        let none = Modifiers::none();
        cx.simulate_mouse_move(grab, None, none);
        cx.run_until_parked();
        let resting = painted_within(cx, "tab-slot-1");
        assert_eq!(resting.len(), 1, "the hovered tab's body: {resting:?}");
        cx.simulate_mouse_down(grab, MouseButton::Left, none);
        for step in [8.0, 120.0] {
            let to = grab + point(px(step), px(0.0));
            cx.simulate_mouse_move(to, MouseButton::Left, none);
        }
        cx.run_until_parked();
        let ghost = painted_within(cx, "tab-ghost");
        assert!(ghost.contains(&resting[0]), "{ghost:?}, wanted {resting:?}");
    }

    fn inked(window: &mut Window) -> Vec<Seen> {
        let sprites = window.rendered_scene().monochrome_sprites.iter();
        let inked = sprites.filter(|sprite| sprite.color.a > 0.0);
        let seen = inked.map(|sprite| sprite.bounds.intersect(&sprite.content_mask.bounds));
        let shown = seen.filter(|bounds| !bounds.is_empty());
        let placed = shown.map(|bounds| {
            let x = px(logical(window, bounds.origin.x));
            let y = px(logical(window, bounds.origin.y));
            (point(x, y), logical(window, bounds.size.width))
        });
        placed.collect()
    }

    fn marks_in(
        cx: &mut gpui::VisualTestContext,
        body: gpui::Bounds<gpui::Pixels>,
    ) -> Vec<String> {
        let all = cx.update(|window, _| inked(window)).into_iter();
        let inside = all.filter(|(at, _)| body.contains(at));
        let mut marks: Vec<String> = inside
            .map(|(at, width)| format!("{:?} {width:.0}", at - body.origin))
            .collect();
        marks.sort();
        marks
    }

    fn body_of(slot: gpui::Bounds<gpui::Pixels>) -> gpui::Bounds<gpui::Pixels> {
        let origin = slot.origin + point(px(3.0), px(8.0));
        gpui::Bounds::new(origin, size(px(234.0), px(BODY_HEIGHT)))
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
    fn a_tab_gliding_into_its_slot_shows_nothing_of_the_neighbour_under_it(
        cx: &mut TestAppContext
    ) {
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
    fn nothing_shows_through_a_chat_held_over_the_tabs_before_they_make_room(
        cx: &mut TestAppContext
    ) {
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

    #[gpui::test]
    fn a_tab_carried_off_the_strip_floats_where_the_hand_holds_it(cx: &mut TestAppContext) {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        let harness = open(cx, tabs, 1);
        let cx = harness.cx;
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        cx.run_until_parked();
        let slot = cx.debug_bounds("tab-slot-0").expect("slot");
        let grab = slot.center();
        let held_by = grab - body_of(slot).origin;
        let none = Modifiers::none();
        cx.simulate_mouse_down(grab, MouseButton::Left, none);
        cx.simulate_mouse_move(grab + point(px(8.0), px(0.0)), MouseButton::Left, none);
        for step in [1.0, 2.0, 3.0] {
            let pointer = point(px(300.0 + 40.0 * step), px(250.0 + 20.0 * step));
            cx.simulate_mouse_move(pointer, MouseButton::Left, none);
            let ghost = cx.debug_bounds("tab-ghost").expect("the carried tab");
            assert_eq!(ghost.origin, pointer - held_by, "no frame behind");
        }
        assert_floats(cx, "tab-ghost");
    }
}
