use std::iter::Peekable;
use std::vec::IntoIter;

use gpui::{AnyElement, InteractiveElement, IntoElement, ParentElement, Styled, div, px};

pub(crate) struct FoldLine {
    pub(crate) depth: u8,
    pub(crate) fold: Option<f32>,
    pub(crate) element: AnyElement,
}

pub(crate) fn nest(
    lines: Vec<FoldLine>,
    pitch: f32,
) -> Vec<AnyElement> {
    let (shown, _) = below(&mut lines.into_iter().peekable(), (None, pitch));
    shown
}

fn below(
    lines: &mut Peekable<IntoIter<FoldLine>>,
    (parent, pitch): (Option<u8>, f32),
) -> (Vec<AnyElement>, f32) {
    let mut shown = Vec::new();
    let mut height = 0.0;
    while let Some(line) = lines.next_if(|line| parent.is_none_or(|depth| line.depth > depth)) {
        height += placed((line, pitch), lines, &mut shown);
    }
    (shown, height)
}

fn placed(
    (line, pitch): (FoldLine, f32),
    lines: &mut Peekable<IntoIter<FoldLine>>,
    shown: &mut Vec<AnyElement>,
) -> f32 {
    shown.push(line.element);
    let Some(share) = line.fold else {
        return pitch;
    };
    let (rows, natural) = below(lines, (Some(line.depth), pitch));
    shown.push(clipped(rows, natural * share, share));
    pitch + natural * share
}

fn clipped(
    rows: Vec<AnyElement>,
    height: f32,
    share: f32,
) -> AnyElement {
    div()
        .debug_selector(|| "fold-clip".into())
        .flex_none()
        .overflow_hidden()
        .h(px(height))
        .opacity(share)
        .child(div().flex().flex_col().children(rows))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    const ROW_PITCH: f32 = 40.0;
    use crate::test_support::measure;

    fn line(
        depth: u8,
        fold: Option<f32>,
    ) -> FoldLine {
        let element = div().flex_none().h(px(ROW_PITCH)).into_any_element();
        FoldLine {
            depth,
            fold,
            element,
        }
    }

    fn stacked(folds: (Option<f32>, Option<f32>)) -> impl IntoElement {
        let (outer, inner) = folds;
        let lines = [(0, outer), (1, inner), (2, None), (1, None), (0, None)];
        let lines = lines.map(|(depth, fold)| line(depth, fold));
        div()
            .flex()
            .flex_col()
            .children(nest(lines.into(), ROW_PITCH))
    }

    #[gpui::test]
    fn a_moving_row_takes_only_its_share_of_the_rows_below_it(cx: &mut TestAppContext) {
        let cases = [
            ("at rest", (None, None), 5.0),
            ("outer half", (Some(0.5), None), 3.5),
            ("both half", (Some(0.5), Some(0.5)), 3.25),
        ];
        for (name, folds, rows) in cases {
            let bounds = measure(&mut *cx, move |_, _| stacked(folds));
            let height = f32::from(bounds.size.height);
            assert!((height - rows * ROW_PITCH).abs() < 1.0, "{name}: {height}");
        }
    }
}
