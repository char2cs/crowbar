use gpui::{
    Context, Entity, IntoElement, Modifiers, MouseButton, ParentElement as _, Render, Styled as _,
    TestAppContext, Window, div, point, px, size,
};
use protocol::PaneId;

use crate::tab_bar::TabBar;

use crate::strip_facts::strip_metrics::{BODY_HEIGHT, SLOT_MAX, body_width};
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

#[path = "preview_held_test.rs"]
mod held;

use held::assert_floats;
