use gpui::{
    App, Div, ElementId, InteractiveElement, IntoElement, ParentElement, Pixels, RenderOnce,
    SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Command, Intent, OperationPhase, Row};
use ui::{Icon, IconName, Palette, Surface, Theme};

use crate::panels::chats::parts::report;
use crate::panels::chats::parts::row_shell;
use crate::panels::chats::parts::spinner_of;
use crate::sidebar::{ICON_SMALL, SPACE_SM, TEXT_SMALL};
use crate::sidebar::{RowAction, RowHandler};

const LABEL_MAX_WIDTH: Pixels = px(96.0);

const DISABLED_OPACITY: f32 = 0.6;

#[derive(IntoElement)]
pub(crate) struct OperationRow {
    pub(crate) row: Row,
    pub(crate) handler: RowHandler,
}

impl RenderOnce for OperationRow {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let Some(operation) = self.row.operation.clone() else {
            return div().into_any_element();
        };
        let id = ElementId::from(SharedString::from(format!(
            "operation-{}",
            self.row.id.as_str()
        )));
        let tail = match &operation.phase {
            OperationPhase::Running => spinner_of(&self.row.id, palette),
            OperationPhase::Failed { reason } => failure(&self.row, reason, &self.handler, palette),
        };
        row_shell(id, self.row.depth, palette)
            .opacity(DISABLED_OPACITY)
            .child(label(
                operation.label,
                Theme::of(window, cx).mono_family(),
                palette,
            ))
            .child(tail)
            .into_any_element()
    }
}

fn label(
    text: String,
    mono: &'static str,
    palette: &Palette,
) -> Div {
    div()
        .debug_selector(|| "row-label".into())
        .flex_1()
        .min_w_0()
        .truncate()
        .font_family(mono)
        .text_size(TEXT_SMALL)
        .text_color(palette.muted_foreground())
        .child(text)
}

fn failure(
    row: &Row,
    reason: &str,
    handler: &RowHandler,
    palette: &Palette,
) -> Div {
    let dismiss = RowAction::Intent(Intent::Send(Command::Dismiss(row.id.clone())));
    let id = ElementId::from(SharedString::from(format!("dismiss-{}", row.id.as_str())));
    let strong = palette.foreground();
    let button = div()
        .id(id)
        .cursor_pointer()
        .text_color(palette.muted_foreground())
        .hover(move |style| style.text_color(strong))
        .child(Icon::new(IconName::XBold).size(ICON_SMALL))
        .on_click(report(handler, dismiss));
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(SPACE_SM)
        .text_size(TEXT_SMALL)
        .child(div().text_color(palette.destructive()).child("failed"))
        .child(
            div()
                .max_w(LABEL_MAX_WIDTH)
                .truncate()
                .text_color(palette.muted_foreground())
                .child(reason.to_owned()),
        )
        .child(button)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use std::rc::Rc;

    use super::*;
    use sidebar::Operation;

    use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X};

    use crate::test_support::{chat, measure, mount, recording_handler};

    const INSIDE: f32 = 7.0;

    fn row_with(phase: OperationPhase) -> Row {
        let mut row = chat("x");
        row.operation = Some(Operation {
            label: "New thread".into(),
            phase,
        });
        row
    }

    #[gpui::test]
    fn a_running_operation_is_one_row_tall(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let bounds = measure(cx, move |_, _| OperationRow {
            row: row_with(OperationPhase::Running),
            handler: Rc::clone(&handler),
        });
        assert_eq!(f32::from(bounds.size.height), 40.0);
    }

    #[gpui::test]
    fn a_pending_title_starts_where_the_landed_one_will(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let cx = mount(cx, move |_, _| OperationRow {
            row: row_with(OperationPhase::Running),
            handler: Rc::clone(&handler),
        });
        let label = cx.debug_bounds("row-label").unwrap_or_default();
        let inset = ROW_MARGIN_X + INDENT_STEP + INSIDE;
        assert_eq!(f32::from(label.left()), inset);
        let spinner = cx.debug_bounds("row-spinner").unwrap_or_default();
        assert_eq!(f32::from(spinner.right()), 294.0 - ROW_MARGIN_X - INSIDE);
    }

    #[gpui::test]
    fn a_failed_row_has_no_leading_mark_either(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let failed = OperationPhase::Failed {
            reason: "no".into(),
        };
        let cx = mount(cx, move |_, _| OperationRow {
            row: row_with(failed.clone()),
            handler: Rc::clone(&handler),
        });
        let label = cx.debug_bounds("row-label").unwrap_or_default();
        let inset = ROW_MARGIN_X + INDENT_STEP + INSIDE;
        assert_eq!(f32::from(label.left()), inset);
        assert_eq!(cx.debug_bounds("row-spinner"), None);
    }

    #[gpui::test]
    fn a_row_without_an_operation_draws_nothing(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let bounds = measure(cx, move |_, _| OperationRow {
            row: chat("x"),
            handler: Rc::clone(&handler),
        });
        assert_eq!(f32::from(bounds.size.height), 0.0);
    }
}
