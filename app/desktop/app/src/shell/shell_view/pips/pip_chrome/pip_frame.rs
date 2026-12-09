use gpui::{
    CursorStyle, Decorations, Div, InteractiveElement as _, MouseButton, ParentElement as _,
    Pixels, Point, ResizeEdge, Styled as _, Window, div, point, px,
};
use ui::{Surface, Theme};

const SHADOW: Pixels = px(10.0);
const ROUNDING: Pixels = px(10.0);

pub(super) fn content_origin(window: &Window) -> Point<Pixels> {
    match window.window_decorations() {
        Decorations::Client { .. } => point(SHADOW, SHADOW),
        Decorations::Server => Point::default(),
    }
}

pub(in crate::shell::shell_view::pips) fn framed(
    content: Div,
    window: &mut Window,
    cx: &gpui::App,
) -> Div {
    if let Decorations::Server = window.window_decorations() {
        return content;
    }
    window.set_client_inset(SHADOW);
    let edge = Theme::of(window, cx).palette(Surface::Window).border();
    let content = content
        .overflow_hidden()
        .rounded(ROUNDING)
        .border_1()
        .border_color(edge)
        .shadow_lg();
    ringed(content)
}

fn ringed(content: Div) -> Div {
    let ring = EDGES.into_iter().map(|(edge, name)| grip(edge, name));
    div().size_full().p(SHADOW).children(ring).child(content)
}

const EDGES: [(ResizeEdge, &str); 8] = [
    (ResizeEdge::Top, "pip-grip-top"),
    (ResizeEdge::Bottom, "pip-grip-bottom"),
    (ResizeEdge::Left, "pip-grip-left"),
    (ResizeEdge::Right, "pip-grip-right"),
    (ResizeEdge::TopLeft, "pip-grip-top-left"),
    (ResizeEdge::TopRight, "pip-grip-top-right"),
    (ResizeEdge::BottomLeft, "pip-grip-bottom-left"),
    (ResizeEdge::BottomRight, "pip-grip-bottom-right"),
];

fn grip(
    edge: ResizeEdge,
    name: &'static str,
) -> Div {
    let at = div()
        .absolute()
        .debug_selector(move || name.into())
        .cursor(cursor_for(edge))
        .on_mouse_down(MouseButton::Left, move |_, window, _| {
            window.start_window_resize(edge);
        });
    match edge {
        ResizeEdge::Top => at.top_0().left(SHADOW).right(SHADOW).h(SHADOW),
        ResizeEdge::Bottom => at.bottom_0().left(SHADOW).right(SHADOW).h(SHADOW),
        ResizeEdge::Left => at.left_0().top(SHADOW).bottom(SHADOW).w(SHADOW),
        ResizeEdge::Right => at.right_0().top(SHADOW).bottom(SHADOW).w(SHADOW),
        ResizeEdge::TopLeft => at.top_0().left_0().size(SHADOW),
        ResizeEdge::TopRight => at.top_0().right_0().size(SHADOW),
        ResizeEdge::BottomLeft => at.bottom_0().left_0().size(SHADOW),
        ResizeEdge::BottomRight => at.bottom_0().right_0().size(SHADOW),
    }
}

const fn cursor_for(edge: ResizeEdge) -> CursorStyle {
    match edge {
        ResizeEdge::Top | ResizeEdge::Bottom => CursorStyle::ResizeUpDown,
        ResizeEdge::Left | ResizeEdge::Right => CursorStyle::ResizeLeftRight,
        ResizeEdge::TopLeft | ResizeEdge::BottomRight => CursorStyle::ResizeUpLeftDownRight,
        ResizeEdge::TopRight | ResizeEdge::BottomLeft => CursorStyle::ResizeUpRightDownLeft,
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Bounds, Context, IntoElement, Modifiers, Render, TestAppContext, size};

    use super::*;

    const WINDOW: (f32, f32) = (500.0, 400.0);

    struct Probe(Rc<Cell<usize>>);

    impl Render for Probe {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            self.0.set(self.0.get() + 1);
            ringed(div().size_full())
        }
    }

    #[gpui::test]
    fn moving_the_pointer_over_a_pip_window_draws_nothing_again(cx: &mut TestAppContext) {
        let drawn = Rc::new(Cell::new(0));
        let (_, window) = cx.add_window_view(|_, _| Probe(Rc::clone(&drawn)));
        window.run_until_parked();
        let before = drawn.get();
        assert!(before > 0, "drawn once");
        for step in 0..20_i16 {
            let at = point(px(100.0 + f32::from(step)), px(100.0));
            window.simulate_mouse_move(at, None, Modifiers::none());
        }
        window.run_until_parked();
        assert_eq!(drawn.get(), before, "every move drew the window again");
    }

    fn grips(cx: &mut TestAppContext) -> Vec<(ResizeEdge, Bounds<Pixels>)> {
        let (_, window) = cx.add_window_view(|_, _| Probe(Rc::default()));
        let (width, height) = WINDOW;
        window.simulate_resize(size(px(width), px(height)));
        window.run_until_parked();
        EDGES
            .into_iter()
            .map(|(edge, name)| (edge, window.debug_bounds(name).expect("a grip")))
            .collect()
    }

    #[gpui::test]
    fn the_ring_outside_the_frame_resizes_from_the_edge_or_corner_under_the_pointer(
        cx: &mut TestAppContext
    ) {
        let (width, height) = WINDOW;
        let ring = f32::from(SHADOW);
        let cases = [
            (ResizeEdge::TopLeft, (0.0, 0.0, ring, ring)),
            (ResizeEdge::TopRight, (width - ring, 0.0, ring, ring)),
            (ResizeEdge::BottomLeft, (0.0, height - ring, ring, ring)),
            (
                ResizeEdge::BottomRight,
                (width - ring, height - ring, ring, ring),
            ),
            (ResizeEdge::Top, (ring, 0.0, width - 2.0 * ring, ring)),
            (
                ResizeEdge::Bottom,
                (ring, height - ring, width - 2.0 * ring, ring),
            ),
            (ResizeEdge::Left, (0.0, ring, ring, height - 2.0 * ring)),
            (
                ResizeEdge::Right,
                (width - ring, ring, ring, height - 2.0 * ring),
            ),
        ];
        let found = grips(cx);
        for (edge, (x, y, w, h)) in cases {
            let want = Bounds::new(point(px(x), px(y)), size(px(w), px(h)));
            let at = found.iter().find(|(grip, _)| *grip == edge);
            assert_eq!(at.map(|(_, bounds)| *bounds), Some(want), "{edge:?}");
        }
    }
}
