mod activity;
mod board_fit;
mod board_run;
mod field;

use std::cmp::Ordering;
use ui::text_size;

use gpui::{
    App, Bounds, Div, FontWeight, Hsla, InteractiveElement as _, IntoElement, PaintQuad,
    ParentElement as _, Pixels, Point, RenderOnce, Styled as _, Window, canvas, div, fill, point,
    px, size,
};
use ui::{Motion, Palette, Surface, Theme};

pub(crate) use board_run::BoardRun;
pub(crate) use field::tone::failed_ink;

use crate::flip_board::activity::Activity;
use crate::flip_board::board_fit::{BoardFit, NUMBERS_HEIGHT};
use crate::flip_board::field::dot_field::{DotField, Drawn, ROWS, columns};
use crate::host_contract::report::MigrationStep;

const WIDTH: f32 = 525.0;
const LARGEST_CELL: f32 = 15.0;
const HALF_DOT_PARTS: f32 = 3.0;
const THINNEST_PARTS: f32 = 30.0;
const SHOWS_ITS_TONE: f32 = 0.5;
const SEGMENTS_TOP: Pixels = px(10.0);
const SEGMENT_SIDE: Pixels = px(5.0);
const SEGMENT_PAD: Pixels = px(6.0);
const SEGMENT_TEXT: gpui::Rems = text_size::of(11.0);
const SEGMENT_LINE: gpui::Rems = text_size::of(16.0);

#[derive(IntoElement)]
pub(crate) struct FlipBoard {
    total: u32,
    current: u32,
    run: BoardRun,
}

impl FlipBoard {
    pub(crate) fn new(
        step: &MigrationStep,
        run: BoardRun,
    ) -> Self {
        Self {
            total: step.total(),
            current: step.index().saturating_sub(1),
            run,
        }
    }

    fn fit(
        &self,
        window: &Window,
    ) -> BoardFit {
        let largest = cell_side(self.total);
        match self.run {
            BoardRun::Running => BoardFit::Numbered(largest),
            BoardRun::Failed => BoardFit::within(largest, f32::from(window.viewport_size().height)),
        }
    }

    fn key(&self) -> &'static str {
        match self.run {
            BoardRun::Running => "startup-board-running",
            BoardRun::Failed => "startup-board-failed",
        }
    }
}

fn counted(count: u32) -> f32 {
    f32::from(u16::try_from(count).unwrap_or(u16::MAX))
}

fn cell_side(total: u32) -> f32 {
    (WIDTH / counted(columns(total))).min(LARGEST_CELL)
}

fn dot_quad(
    origin: Point<Pixels>,
    place: (u32, f32),
    shown: (f32, Hsla),
) -> PaintQuad {
    let ((index, cell), (value, color)) = (place, shown);
    let (column, row) = (counted(index / ROWS), counted(index % ROWS));
    let wide = cell / HALF_DOT_PARTS;
    let turned = (value * std::f32::consts::PI).cos().abs();
    let tall = (wide * turned).max(cell / THINNEST_PARTS);
    let centre = |at: f32| at.mul_add(cell, cell / 2.0);
    let corner = point(px(centre(column) - wide), px(centre(row) - tall));
    let extent = size(px(wide * 2.0), px(tall * 2.0));
    fill(Bounds::new(origin + corner, extent), color).corner_radii(px(wide.min(tall)))
}

fn dot_color(
    (tone, value): Drawn,
    palette: &Palette,
) -> Hsla {
    if value > SHOWS_ITS_TONE {
        return tone.color(palette);
    }
    palette.border()
}

fn painted(
    dots: Vec<(Hsla, f32)>,
    (total, cell): (u32, f32),
) -> Div {
    let paint = move |bounds: Bounds<Pixels>, (), window: &mut Window, _: &mut App| {
        let quads = (0..)
            .zip(&dots)
            .map(|(index, &(color, value))| dot_quad(bounds.origin, (index, cell), (value, color)));
        quads.for_each(|quad| window.paint_quad(quad));
    };
    div()
        .w(px(cell * counted(columns(total))))
        .h(px(cell * counted(ROWS)))
        .debug_selector(|| "startup-board".into())
        .child(canvas(|_, _, _| (), paint).size_full())
}

fn segment(
    number: u32,
    (current, run): (u32, BoardRun),
    palette: &Palette,
) -> Div {
    let at = number.saturating_sub(1);
    let (ink, rule, weight) = match (at.cmp(&current), run) {
        (Ordering::Less, _) => (
            palette.foreground(),
            palette.foreground(),
            FontWeight::NORMAL,
        ),
        (Ordering::Greater, _) => (
            palette.muted_foreground(),
            palette.border(),
            FontWeight::NORMAL,
        ),
        (_, BoardRun::Running) => (
            palette.pane_accent(),
            palette.pane_accent(),
            FontWeight::SEMIBOLD,
        ),
        (_, BoardRun::Failed) => (failed_ink(), failed_ink(), FontWeight::SEMIBOLD),
    };
    div()
        .flex_1()
        .flex()
        .justify_center()
        .mx(SEGMENT_SIDE)
        .pt(SEGMENT_PAD)
        .border_t_2()
        .border_color(rule)
        .text_color(ink)
        .font_weight(weight)
        .child(number.to_string())
}

fn numbers(
    (total, state): (u32, (u32, BoardRun)),
    width: f32,
    theme: &Theme,
) -> Div {
    let palette = theme.palette(Surface::Window);
    div()
        .flex()
        .w(px(width))
        .h(px(NUMBERS_HEIGHT))
        .pt(SEGMENTS_TOP)
        .font_family(theme.mono_family())
        .text_size(SEGMENT_TEXT)
        .line_height(SEGMENT_LINE)
        .children((1..=total).map(|n| segment(n, state, &palette)))
}

impl RenderOnce for FlipBoard {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let fit = self.fit(window);
        let field = window.use_keyed_state(self.key(), cx, |_, _| DotField::default());
        let clock = (cx.background_executor().now(), Motion::of(cx));
        let board = (self.total, (self.current, self.run));
        let (dots, activity) = field.update(cx, |field, _| field.step(board, clock));
        if activity == Activity::Moving {
            window.request_animation_frame();
        }
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let inked = dots
            .into_iter()
            .map(|dot| (dot_color(dot, &palette), dot.1));
        let dots = painted(inked.collect(), (self.total, fit.cell()));
        let numbers = matches!(fit, BoardFit::Numbered(_)).then(|| {
            let width = WIDTH * fit.cell() / cell_side(self.total);
            numbers((self.total, (self.current, self.run)), width, &theme)
        });
        div()
            .flex()
            .flex_col()
            .items_center()
            .w(px(WIDTH))
            .child(dots)
            .children(numbers)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext};

    use super::*;
    use crate::flip_board::field::tone::Tone;

    #[test]
    fn cells_shrink_only_once_the_blocks_no_longer_fit() {
        const CASES: &[(u32, f32)] = &[(1, 15.0), (5, 15.0), (10, 7.5)];
        for &(total, side) in CASES {
            assert!((cell_side(total) - side).abs() < 1e-5, "{total}");
        }
    }

    #[test]
    fn a_dot_thins_as_it_turns_over() {
        const CASES: &[(f32, f32)] = &[(0.0, 10.0), (0.5, 1.0), (1.0, 10.0)];
        for &(value, height) in CASES {
            let quad = dot_quad(Point::default(), (0, 15.0), (value, Hsla::default()));
            let drawn = f32::from(quad.bounds.size.height);
            assert!((drawn - height).abs() < 1e-4, "{value}: {drawn}");
        }
    }

    #[gpui::test]
    fn a_dot_shows_its_tone_only_past_half_way(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let palette = cx.update(|cx| Theme::app(cx).palette(Surface::Window));
        let (ink, off) = (palette.foreground(), palette.border());
        for (value, color) in [(0.0, off), (0.5, off), (0.51, ink), (1.0, ink)] {
            assert_eq!(dot_color((Tone::Ink, value), &palette), color, "{value}");
        }
    }

    struct Shown(BoardRun);

    impl gpui::Render for Shown {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut gpui::Context<'_, Self>,
        ) -> impl IntoElement {
            let step = MigrationStep::new(2, "index chats", 2, 10);
            div().child(FlipBoard::new(&step, self.0))
        }
    }

    fn shown(
        cx: &mut TestAppContext,
        run: BoardRun,
    ) -> &mut VisualTestContext {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let (_, cx) = cx.add_window_view(move |_, _| Shown(run));
        cx.run_until_parked();
        cx
    }

    #[gpui::test]
    fn ten_steps_still_fill_525(cx: &mut TestAppContext) {
        for run in [BoardRun::Running, BoardRun::Failed] {
            let cx = shown(cx, run);
            let board = cx.debug_bounds("startup-board").expect("the board");
            assert_eq!(board.size, size(px(525.0), px(97.5)), "{run:?}");
        }
    }
}
