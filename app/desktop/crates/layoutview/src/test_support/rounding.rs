use gpui::{Bounds, Pixels, TestAppContext};
use layout::Layout;

use crate::host::pane::pane_hole::PaneHole;
use crate::test_support::{FakeSource, open_with, pane_id, resting_holes};

fn inside_arc(
    (dx, dy): (f32, f32),
    r: f32,
) -> bool {
    dx >= r || dy >= r || (r - dx).hypot(r - dy) <= r + 0.01
}

pub(crate) fn assert_stands_inside(
    part: Bounds<Pixels>,
    hole: &PaneHole,
) {
    let left = f32::from(part.left()) - hole.rect.x;
    let top = f32::from(part.top()) - hole.rect.y;
    let right = hole.rect.x + hole.rect.width - f32::from(part.right());
    let bottom = hole.rect.y + hole.rect.height - f32::from(part.bottom());
    let corners = [
        ((left, top), hole.radius.top_left),
        ((right, top), hole.radius.top_right),
        ((left, bottom), hole.radius.bottom_left),
        ((right, bottom), hole.radius.bottom_right),
    ];
    let all = corners.into_iter().all(|(at, r)| inside_arc(at, r));
    assert!(all, "{part:?} runs over the rounding of {hole:?}");
}

pub(crate) fn assert_drawn_inside_its_clip(
    cx: &mut TestAppContext,
    layout: &Layout,
    pane: &'static str,
) {
    let source = FakeSource::starting_at_first_tab().native(pane_id(pane));
    let harness = open_with(cx, layout, source);
    let (view, cx) = (harness.view, harness.cx);
    let (content, chrome) = view.read_with(cx, |view, _| (view.local(), view.chrome));
    let tab = layout.showing("").expect("a tab");
    let web = FakeSource::starting_at_first_tab();
    let holes = resting_holes(tab, (content, chrome), &web);
    let hole = holes.iter().find(|hole| hole.pane == pane_id(pane));
    let hole = hole.expect("a web view's hole");
    assert!(hole.radius.bottom_left > 0.0, "a rounded surface: {hole:?}");
    let selector: &'static str = Box::leak(format!("pane-part-{pane}").into_boxed_str());
    assert_stands_inside(cx.debug_bounds(selector).expect("the part"), hole);
}
