use std::time::Instant;

use gpui::{
    AnyElement, InteractiveElement as _, IntoElement as _, ParentElement as _, Pixels, Point,
    Styled as _, div, px,
};
use protocol::PaneId;
use ui::{Float, Motion, Portal, layer};

use crate::gesture::DragSession;
use crate::strip::span::Span;
use crate::strip::strip_metrics::{BODY_INSET, body_width, slot_width};
use crate::tab::{MemberView, ShellLook, TabShell};
use crate::tab_bar::TabBar;

const PREVIEW: &str = "tab-preview";
const GHOST: &str = "tab-ghost";

impl TabBar {
    #[must_use]
    pub fn preview(
        &self,
        pane: &PaneId,
    ) -> Option<AnyElement> {
        let tab = self
            .tabs
            .iter()
            .find(|tab| tab.members.iter().any(|member| &member.pane == pane))?;
        let member = self.member(pane)?.clone();
        let width = body_width(slot_width(self.tabs.len() + 1, self.strip_width()));
        let held = self.held_offset();
        let lift = f32::from(u8::from(held.is_none()));
        let look = (self.resting_look(tab.id), width);
        let shell = carried(PREVIEW, vec![member], look).lifted(lift);
        let (dx, dy) = held.unwrap_or_default();
        let preview = div()
            .debug_selector(|| PREVIEW.into())
            .relative()
            .left(px(dx))
            .top(px(dy))
            .child(shell);
        Some(preview.into_any_element())
    }

    pub(crate) fn member(
        &self,
        pane: &PaneId,
    ) -> Option<&MemberView> {
        self.tabs
            .iter()
            .flat_map(|tab| &tab.members)
            .find(|member| &member.pane == pane)
    }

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

fn carried(
    id: &'static str,
    members: Vec<MemberView>,
    (look, width): (ShellLook, f32),
) -> TabShell {
    TabShell {
        id: id.into(),
        members,
        look,
        width,
        hover: 1.0,
        merged: (0.0, 0.0),
        depth: None,
        lift: 0.0,
        on_close: None,
        on_member_press: None,
        pinned: false,
    }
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
    use gpui::{
        Context, Entity, IntoElement, Modifiers, MouseButton, ParentElement as _, Render,
        Styled as _, TestAppContext, Window, div, point, px, size,
    };
    use protocol::PaneId;

    use crate::tab_bar::TabBar;

    use crate::strip::strip_metrics::{BODY_HEIGHT, SLOT_MAX, body_width};
    use crate::test_support::{open, open_floating, pinned, view};

    struct Previewed(Entity<TabBar>);

    impl Render for Previewed {
        fn render(
            &mut self,
            _window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let preview = self.0.read(cx).preview(&PaneId::new("b").expect("id"));
            div().flex().items_start().children(preview)
        }
    }

    #[gpui::test]
    fn a_member_previews_as_a_tab_as_wide_as_a_tab_joining_the_strip(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.simulate_resize(size(px(611.0), px(400.0)));
        cx.run_until_parked();
        let joined = bar.read_with(cx, |bar, _| bar.strip_width() / 3.0);
        assert!(joined < SLOT_MAX, "the strip is narrow enough to share");
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar));
        lifted.run_until_parked();
        let bounds = lifted
            .debug_bounds("tab-preview")
            .expect("a preview is drawn");
        assert_eq!(bounds.size.width, px(body_width(joined)), "joined width");
        assert_eq!(bounds.size.height, px(BODY_HEIGHT), "a tab's height");
    }

    fn held_preview_origin(
        at: gpui::Point<gpui::Pixels>,
        cx: &mut TestAppContext,
    ) -> gpui::Point<gpui::Pixels> {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["a2", "b"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.simulate_resize(size(px(611.0), px(400.0)));
        cx.run_until_parked();
        let subject = layout::DragSubject::Pane(PaneId::new("b").expect("id"));
        bar.update(cx, |bar, cx| bar.hover_at((at, Some(&subject)), cx));
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar));
        lifted.run_until_parked();
        lifted
            .debug_bounds("tab-preview")
            .expect("a preview is drawn")
            .origin
    }

    #[gpui::test]
    fn a_member_held_over_the_strip_is_pinned_to_the_tab_row(cx: &mut TestAppContext) {
        let low_in_the_row = point(px(-3.0 + 250.0), px(35.0));
        let origin = held_preview_origin(low_in_the_row, cx);
        assert_eq!(origin, point(px(0.0), px(8.0 - 20.0)), "raised");
    }

    #[gpui::test]
    fn a_pane_no_tab_lists_has_no_preview(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let unlisted = PaneId::new("z").expect("id");
        let preview = harness
            .bar
            .read_with(harness.cx, |bar, _| bar.preview(&unlisted).is_none());
        assert!(preview, "nothing to preview");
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

    type Paint = (Option<gpui::Hsla>, gpui::Hsla);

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

    fn grounds_within(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) -> Vec<gpui::Hsla> {
        let area = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, cx| {
            let chrome = ui::Theme::of(cx).palette(ui::Surface::Chrome);
            let ground = chrome.sidebar_solid();
            let scale = window.scale_factor();
            let wanted = f32::from(area.size.width) * scale;
            let quads = window.painted_quads().into_iter();
            let around = quads.filter(|quad| quad.bounds.size.width.as_f32() >= wanted);
            let fills = around.filter_map(|quad| quad.background.as_solid());
            let mut grounds: Vec<_> = fills.filter(|fill| *fill == ground).collect();
            grounds.dedup();
            grounds
        })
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
    fn a_pane_s_preview_stands_on_that_colour_until_the_strip_takes_it(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["a2", "b"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar.clone()));
        lifted.run_until_parked();
        assert_eq!(grounds_within(lifted, "tab-preview").len(), 1, "free");
        let subject = layout::DragSubject::Pane(PaneId::new("b").expect("id"));
        let over_the_strip = (point(px(250.0), px(21.0)), Some(&subject));
        bar.update(lifted, |bar, cx| bar.hover_at(over_the_strip, cx));
        lifted.update(|window, _| window.refresh());
        lifted.run_until_parked();
        assert_eq!(grounds_within(lifted, "tab-preview"), Vec::new(), "held");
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

    type Seen = (gpui::Point<gpui::Pixels>, f32);

    fn logical(
        window: &Window,
        value: gpui::ScaledPixels,
    ) -> f32 {
        value.as_f32() / window.scale_factor()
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

    #[gpui::test]
    fn a_pane_lifted_out_of_its_tab_is_previewed_as_a_floating_tab(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["a2", "b"])], 2);
        let (bar, cx) = (harness.bar, harness.cx);
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar));
        lifted.run_until_parked();
        assert_floats(lifted, "tab-preview");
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

    mod held {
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
    }

    use held::assert_floats;
}
