use std::sync::Arc;

use gpui::{App, FontWeight, Pixels, SharedString, TextRun, WindowTextSystem, font, px};
use sidebar::{Operation, OperationPhase, Row};
use ui::Theme;

use crate::panels::chats::row_elements::text_inset;
use crate::sidebar::{SCALED_SMALL, reason_height};

const MAX_REASON_LINES: usize = 12;

#[derive(Debug, Clone, Copy, Default, PartialEq)]
pub(crate) struct ReasonFit {
    width: f32,
    rem: Pixels,
    family: &'static str,
    ui_scale: f32,
}

impl ReasonFit {
    pub(crate) fn of(
        width: f32,
        cx: &App,
    ) -> Self {
        let theme = Theme::app(cx);
        Self {
            width,
            rem: theme.rem_size(),
            family: theme.ui_family(),
            ui_scale: theme.ui_scale(),
        }
    }

    pub(crate) fn lines(
        &self,
        row: &Row,
        cx: &App,
    ) -> u8 {
        let Some(reason) = row.operation.as_ref().and_then(failed_reason) else {
            return 0;
        };
        let room = px((self.width - text_inset(row.depth)).max(1.0));
        let wrapped = self.wrapped(reason, room, cx);
        u8::try_from(wrapped.clamp(1, MAX_REASON_LINES)).unwrap_or(1)
    }

    pub(crate) fn lines_at(
        &self,
        rows: &[Row],
        at: usize,
        cx: &App,
    ) -> u8 {
        rows.get(at).map_or(0, |row| self.lines(row, cx))
    }

    pub(crate) fn tree_lines(
        &self,
        row: &Row,
        cx: &App,
    ) -> u8 {
        if !row.draws_as_operation() {
            return 0;
        }
        self.lines(row, cx)
    }

    pub(crate) fn tree_height(
        &self,
        row: &Row,
        cx: &App,
    ) -> f32 {
        reason_height(self.tree_lines(row, cx), self.ui_scale)
    }

    pub(crate) fn width(&self) -> f32 {
        self.width
    }

    pub(crate) fn ui_scale(&self) -> f32 {
        self.ui_scale
    }

    fn wrapped(
        &self,
        reason: &str,
        room: Pixels,
        cx: &App,
    ) -> usize {
        let mut face = font(self.family);
        face.weight = FontWeight::MEDIUM;
        let text = SharedString::from(reason.to_owned());
        let run = TextRun {
            len: text.len(),
            font: face,
            color: gpui::black(),
            background_color: None,
            underline: None,
            strikethrough: None,
        };
        let system = WindowTextSystem::new(Arc::clone(cx.text_system()));
        let size = SCALED_SMALL.to_pixels(self.rem);
        match system.shape_text(text, size, &[run], Some(room), None) {
            Ok(lines) => lines
                .iter()
                .map(|line| line.wrap_boundaries().len() + 1)
                .sum(),
            Err(error) => {
                tracing::warn!(%error, "a failure reason could not be measured");
                MAX_REASON_LINES
            },
        }
    }
}

pub(crate) fn failed_reason(operation: &Operation) -> Option<&str> {
    match &operation.phase {
        OperationPhase::Failed { reason } => Some(reason),
        OperationPhase::Running => None,
    }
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
        (250.0, 400, 12, 12),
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
        cx.read(|cx| ReasonFit::of(width, cx).lines(&row, cx))
    }
}
