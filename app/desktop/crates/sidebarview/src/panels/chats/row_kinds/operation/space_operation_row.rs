use std::rc::Rc;

use gpui::{
    AnyElement, App, ClickEvent, Div, InteractiveElement, IntoElement, ParentElement, RenderOnce,
    SharedString, Styled, Window, div, px,
};
use sidebar::{Command, Intent, OperationId, OperationPhase, RowId, SpaceOperation};
use ui::{Button, ButtonSize, ButtonVariant, Icon, IconName, Palette, Surface, Theme, Tooltip};

use crate::panels::chats::row_elements::report;
use crate::panels::chats::row_elements::spinner_of;
use crate::panels::chats::row_kinds::operation::failure_buttons::{glyph_button, sending};
use crate::sidebar::{ICON_MEDIUM, SCALED_SMALL, SPACE_LG, SPACE_MD, SPACE_SM};
use crate::sidebar::{RowAction, RowHandler};

#[derive(IntoElement)]
pub(crate) struct SpaceOperationRow {
    pub(crate) operation: SpaceOperation,
    pub(crate) handler: RowHandler,
}

impl RenderOnce for SpaceOperationRow {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let lead = match self.operation.operation.phase {
            OperationPhase::Running => {
                spinner_of(&RowId::from(self.operation.id.as_str()), &palette)
            },
            OperationPhase::Failed { .. } => failed_mark(&palette),
        };
        let actions = self.actions(&palette);
        div()
            .debug_selector(|| "space-operation".into())
            .flex()
            .gap(SPACE_MD)
            .px(SPACE_LG)
            .py(SPACE_SM)
            .text_size(SCALED_SMALL)
            .text_color(palette.muted_foreground())
            .child(lead)
            .child(header_text(&self.operation))
            .child(actions)
    }
}

impl SpaceOperationRow {
    fn actions(
        &self,
        palette: &Palette,
    ) -> Div {
        let cancel = self
            .operation
            .cancel()
            .map(|operation| cancel_button(operation, Rc::clone(&self.handler)));
        let dismiss = self
            .operation
            .failed()
            .map(|operation| dismiss_button(&operation, (&self.handler, palette)));
        let retry = self
            .operation
            .retry()
            .map(|operation| retry_button(operation, Rc::clone(&self.handler)));
        div()
            .flex()
            .flex_none()
            .items_center()
            .self_start()
            .gap(SPACE_MD)
            .children(cancel)
            .children(retry)
            .children(dismiss)
    }
}

fn dismiss_button(
    operation: &OperationId,
    (handler, palette): (&RowHandler, &Palette),
) -> AnyElement {
    let id = format!("space-operation-dismiss-{}", operation.as_str());
    let command = Command::Dismiss(RowId::from(operation.as_str()));
    let click = report(handler, sending(command));
    let button = glyph_button((id.clone(), IconName::XBold), click, palette);
    let button = Tooltip::new(SharedString::from(id), "Dismiss", button);
    div()
        .debug_selector(|| "space-operation-dismiss".into())
        .flex()
        .items_center()
        .child(button)
        .into_any_element()
}

fn header_text(shown: &SpaceOperation) -> Div {
    let text = div().flex_1().min_w_0();
    let Some(detail) = shown.operation.detail.as_ref() else {
        return text.child(shown.text());
    };
    let line = format!("{} · {detail}", shown.text());
    text.truncate()
        .debug_selector(|| "space-operation-detail".into())
        .child(line)
}

fn retry_button(
    operation: OperationId,
    handler: RowHandler,
) -> AnyElement {
    ghost_button(
        ("space-operation-retry", "Retry"),
        Command::RetryOperation(operation),
        handler,
    )
}

fn cancel_button(
    operation: OperationId,
    handler: RowHandler,
) -> AnyElement {
    ghost_button(
        ("space-operation-cancel", "Cancel"),
        Command::CancelOperation(operation),
        handler,
    )
}

fn ghost_button(
    (id, label): (&'static str, &'static str),
    command: Command,
    handler: RowHandler,
) -> AnyElement {
    let send = move |_: &ClickEvent, window: &mut Window, cx: &mut App| {
        let intent = Intent::Send(command.clone());
        handler(RowAction::Intent(intent), window, cx);
    };
    let button = Button::new(id, label)
        .variant(ButtonVariant::Ghost)
        .size(ButtonSize::Xs)
        .on(Surface::Chrome)
        .on_click(send);
    div()
        .debug_selector(move || id.into())
        .child(button)
        .into_any_element()
}

fn failed_mark(palette: &Palette) -> Div {
    div().mt(px(2.0)).child(
        Icon::new(IconName::WarningCircle)
            .size(ICON_MEDIUM)
            .color(palette.warning()),
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{hover, mount, press, recording_handler};
    use gpui::{TestAppContext, VisualTestContext};

    fn held(phase: OperationPhase) -> SpaceOperation {
        SpaceOperation::new(OperationId::from("op"), "Import".into(), phase)
    }

    fn drawn(
        cx: &mut TestAppContext,
        operation: SpaceOperation,
    ) -> &mut VisualTestContext {
        let (handler, _) = recording_handler();
        mount(cx, move |_, _| SpaceOperationRow {
            operation: operation.clone(),
            handler: Rc::clone(&handler),
        })
    }

    #[gpui::test]
    fn a_running_operation_shows_a_spinner_and_no_retry(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let cx = mount(cx, move |_, _| SpaceOperationRow {
            operation: held(OperationPhase::Running),
            handler: Rc::clone(&handler),
        });
        assert!(cx.debug_bounds("space-operation").is_some());
        assert!(cx.debug_bounds("row-spinner").is_some());
        assert!(cx.debug_bounds("space-operation-retry").is_none());
    }

    fn daemon(phase: OperationPhase) -> SpaceOperation {
        let mut shown = held(phase);
        shown.operation.id = Some(OperationId::from("op"));
        shown
    }

    #[gpui::test]
    fn a_running_daemon_operation_can_be_cancelled(cx: &mut TestAppContext) {
        let (handler, seen) = recording_handler();
        let cx = mount(cx, move |_, _| SpaceOperationRow {
            operation: daemon(OperationPhase::Running),
            handler: Rc::clone(&handler),
        });
        press(cx, "space-operation-cancel");
        let cancelled = Intent::Send(Command::CancelOperation(OperationId::from("op")));
        assert_eq!(*seen.borrow(), [RowAction::Intent(cancelled)]);
    }

    #[gpui::test]
    fn progress_follows_the_label_without_making_the_header_taller(cx: &mut TestAppContext) {
        let cases = [
            None,
            Some("42% · cloning".to_owned()),
            Some("cloning ".repeat(80)),
        ];
        let mut heights = Vec::new();
        for detail in cases {
            let mut shown = daemon(OperationPhase::Running);
            shown.operation.detail.clone_from(&detail);
            let cx = drawn(&mut *cx, shown);
            let drawn = cx.debug_bounds("space-operation-detail");
            assert_eq!(drawn.is_some(), detail.is_some(), "{detail:?}");
            heights.push(cx.debug_bounds("probe").unwrap_or_default().size.height);
        }
        assert_eq!(heights, [heights[0]; 3]);
    }

    #[gpui::test]
    fn the_dismiss_x_says_what_it_is(cx: &mut TestAppContext) {
        let cx = drawn(
            cx,
            held(OperationPhase::Failed {
                reason: "no".into(),
            }),
        );
        hover(cx, "space-operation-dismiss");
        assert!(
            cx.debug_bounds("tooltip-space-operation-dismiss-op")
                .is_some()
        );
    }

    #[gpui::test]
    fn retry_and_dismiss_share_one_centre_line_however_long_the_reason(cx: &mut TestAppContext) {
        for reason in ["no".to_owned(), "not inside this space ".repeat(8)] {
            let cx = drawn(&mut *cx, held(OperationPhase::Failed { reason }));
            let retry = cx.debug_bounds("space-operation-retry").unwrap_or_default();
            let dismiss = cx
                .debug_bounds("space-operation-dismiss")
                .unwrap_or_default();
            assert_eq!(
                retry.size.height,
                px(24.0),
                "the button, not a stretched box"
            );
            assert_eq!(retry.center().y, dismiss.center().y);
        }
    }

    #[gpui::test]
    fn nothing_else_offers_cancel(cx: &mut TestAppContext) {
        let failed = daemon(OperationPhase::Failed {
            reason: "no".into(),
        });
        for operation in [failed, held(OperationPhase::Running)] {
            let cx = drawn(&mut *cx, operation);
            assert!(cx.debug_bounds("space-operation-cancel").is_none());
        }
    }

    #[gpui::test]
    fn a_failure_that_cannot_be_retried_is_still_dismissed(cx: &mut TestAppContext) {
        let failed = held(OperationPhase::Failed {
            reason: "no".into(),
        });
        let cx = drawn(cx, failed.without_retry());
        assert!(cx.debug_bounds("space-operation-retry").is_none());
        assert!(cx.debug_bounds("space-operation-dismiss").is_some());
    }

    #[gpui::test]
    fn a_failed_operation_can_be_dismissed_by_its_id(cx: &mut TestAppContext) {
        let (handler, seen) = recording_handler();
        let failed = OperationPhase::Failed {
            reason: "no".into(),
        };
        let cx = mount(cx, move |_, _| SpaceOperationRow {
            operation: held(failed.clone()),
            handler: Rc::clone(&handler),
        });
        press(cx, "space-operation-dismiss");
        let dismissed = Intent::Send(Command::Dismiss(RowId::from("op")));
        assert_eq!(*seen.borrow(), [RowAction::Intent(dismissed)]);
    }

    #[gpui::test]
    fn a_failed_operation_offers_retry_for_that_operation(cx: &mut TestAppContext) {
        let (handler, seen) = recording_handler();
        let failed = OperationPhase::Failed {
            reason: "no".into(),
        };
        let cx = mount(cx, move |_, _| SpaceOperationRow {
            operation: held(failed.clone()),
            handler: Rc::clone(&handler),
        });
        assert!(cx.debug_bounds("row-spinner").is_none());
        press(cx, "space-operation-retry");
        let retried = Intent::Send(Command::RetryOperation(OperationId::from("op")));
        assert!(
            matches!(seen.borrow().as_slice(), [RowAction::Intent(intent)] if *intent == retried)
        );
    }
}
