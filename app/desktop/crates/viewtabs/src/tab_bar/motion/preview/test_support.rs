use gpui::{
    Context, Entity, IntoElement, ParentElement as _, Render, Styled as _, Window, div, px, size,
};
use protocol::PaneId;

use crate::strip::strip_metrics::BODY_HEIGHT;
use crate::tab_bar::TabBar;

pub(super) struct Previewed(pub(super) Entity<TabBar>);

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

type Shape = (Vec<[f32; 4]>, Vec<gpui::Size<gpui::Pixels>>);

pub(super) fn grounds_within(
    cx: &mut gpui::VisualTestContext,
    selector: &'static str,
) -> Vec<gpui::Hsla> {
    let area = cx.debug_bounds(selector).expect(selector);
    cx.update(|window, cx| {
        let chrome = ui::Theme::of(window, cx).palette(ui::Surface::Chrome);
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

pub(super) fn painted_paths(window: &mut Window) -> Vec<f32> {
    let (mut paints, mut curves, mut tiles) = (Vec::new(), Vec::new(), Vec::new());
    let paths = window.rendered_scene().paths.iter();
    paths.for_each(|path| path.append_to(&mut paints, &mut curves, &mut tiles));
    let seen = paints
        .iter()
        .filter(|paint| paint.color.as_solid().is_some_and(|fill| fill.a > 0.0));
    let bottoms = seen.map(|paint| logical(window, paint.bounds.bottom()).round());
    bottoms.collect()
}

pub(super) fn logical(
    window: &Window,
    value: gpui::ScaledPixels,
) -> f32 {
    value.as_f32() / window.scale_factor()
}

pub(super) fn paths_across(
    window: &mut Window,
    area: gpui::Bounds<gpui::Pixels>,
) -> usize {
    let top = f32::from(area.top());
    let bottoms = painted_paths(window).into_iter();
    bottoms.filter(|bottom| *bottom > top).count()
}

pub(super) fn rounding(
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

pub(super) fn shape_of(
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
        let chrome = ui::Theme::of(window, cx).palette(ui::Surface::Chrome);
        shape_of(window, chrome.sidebar_solid())
    });
    assert!(!corners.is_empty(), "a body is painted");
    let rounded = f32::from(ui::radius::LG);
    let mut radii = corners.iter().flatten();
    let closed = radii.all(|radius| (radius - rounded).abs() < f32::EPSILON);
    assert!(closed, "{corners:?}");
    assert_eq!(grounds, [body.size], "opaque, and no wider than the tab");
}
