use std::collections::HashMap;
use std::sync::Arc;

use gpui::{App, FontWeight, Pixels, SharedString, TextRun, WindowTextSystem, font, px};
use sidebar::{Operation, OperationPhase, Row};

use crate::panels::chats::row_elements::text_inset;
use crate::panels::chats::row_kinds::operation::reason::ReasonFit;
use crate::sidebar::SCALED_SMALL;

pub(crate) const MAX_REASON_LINES: usize = 12;

const GLYPHS_ON_A_LINE_AT_MOST: usize = 400;

type Measured = (String, u8, u32);

#[derive(Default)]
pub(crate) struct ReasonLines {
    face: ReasonFit,
    held: HashMap<Measured, u8>,
}

impl ReasonLines {
    pub(crate) fn of(
        &mut self,
        (row, depth): (&Row, u8),
        fit: ReasonFit,
        cx: &App,
    ) -> u8 {
        let Some(reason) = row.operation.as_ref().and_then(failed_reason) else {
            return 0;
        };
        if !self.face.same_face(&fit) {
            self.clear();
            self.face = fit;
        }
        let key = (reason.to_owned(), depth, fit.width.to_bits());
        if let Some(lines) = self.held.get(&key) {
            return *lines;
        }
        let room = px((fit.width - text_inset(depth)).max(1.0));
        let lines = wrapped(reason, (fit, room), cx);
        self.held.insert(key, lines);
        lines
    }

    pub(crate) fn in_tree(
        &mut self,
        row: &Row,
        fit: ReasonFit,
        cx: &App,
    ) -> u8 {
        if !row.draws_as_operation() {
            return 0;
        }
        self.of((row, row.depth), fit, cx)
    }

    pub(crate) fn clear(&mut self) {
        self.held.clear();
    }
}

pub(crate) fn failed_reason(operation: &Operation) -> Option<&str> {
    match &operation.phase {
        OperationPhase::Failed { reason } => Some(reason),
        OperationPhase::Running => None,
    }
}

fn wrapped(
    reason: &str,
    (fit, room): (ReasonFit, Pixels),
    cx: &App,
) -> u8 {
    let mut face = font(fit.family);
    face.weight = FontWeight::MEDIUM;
    let size = SCALED_SMALL.to_pixels(fit.rem);
    let held = MAX_REASON_LINES * GLYPHS_ON_A_LINE_AT_MOST;
    let text = SharedString::from(reason.chars().take(held).collect::<String>());
    let run = TextRun {
        len: text.len(),
        font: face,
        color: gpui::black(),
        background_color: None,
        underline: None,
        strikethrough: None,
    };
    let system = WindowTextSystem::new(Arc::clone(cx.text_system()));
    let shaped = system.shape_text(text, size, &[run], Some(room), None);
    let lines = match shaped {
        Ok(lines) => lines
            .iter()
            .map(|line| line.wrap_boundaries().len() + 1)
            .sum(),
        Err(error) => {
            tracing::warn!(%error, "a failure reason could not be measured");
            MAX_REASON_LINES
        },
    };
    u8::try_from(lines.clamp(1, MAX_REASON_LINES)).unwrap_or(1)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::chat;

    fn failed(reason: &str) -> Row {
        let mut row = chat("x");
        let reason = reason.into();
        row.operation = Some(Operation {
            label: "New thread".into(),
            phase: OperationPhase::Failed { reason },
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    const CASES: [(f32, usize, u8, u8); 4] = [
        (294.0, 0, 0, 0),
        (294.0, 1, 1, 1),
        (250.0, 40, 4, 8),
        (250.0, 4000, 12, 12),
    ];

    #[gpui::test]
    fn a_reason_asks_for_the_lines_its_text_takes(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        for (width, words, least, most) in CASES {
            let lines = asked(cx, width, words);
            assert!((least..=most).contains(&lines), "{width} {words}: {lines}");
        }
    }

    fn asked(
        cx: &TestAppContext,
        width: f32,
        words: usize,
    ) -> u8 {
        let row = match words {
            0 => chat("x"),
            _ => failed("word ".repeat(words).trim_end()),
        };
        let mut reasons = ReasonLines::default();
        cx.read(|cx| reasons.of((&row, 0), ReasonFit::of(width, cx), cx))
    }

    const SEEN: u8 = 99;

    #[gpui::test]
    fn scrolling_past_twenty_failed_rows_measures_nothing_again(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let rows: Vec<Row> = (0..20).map(|at| failed(&format!("no {at}"))).collect();
        let mut reasons = ReasonLines::default();
        cx.read(|cx| scrolled(&mut reasons, &rows, cx));
        reasons.held.values_mut().for_each(|lines| *lines = SEEN);
        let again = cx.read(|cx| scrolled(&mut reasons, &rows, cx));
        assert_eq!(again, vec![SEEN; 100]);
    }

    fn scrolled(
        reasons: &mut ReasonLines,
        rows: &[Row],
        cx: &App,
    ) -> Vec<u8> {
        let fit = ReasonFit::of(294.0, cx);
        let passed = rows.iter().cycle().take(100);
        passed.map(|row| reasons.in_tree(row, fit, cx)).collect()
    }
}
