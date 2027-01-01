use std::rc::Rc;

use gpui::{
    AnyElement, App, ClickEvent, Div, ElementId, InteractiveElement, IntoElement, ParentElement,
    SharedString, Stateful, StatefulInteractiveElement, Styled, Window, div,
};
use sidebar::{Command, Intent, Row, RowVerb};
use ui::{ClickTarget as _, Icon, IconName, Palette, Tooltip};

use crate::panels::chats::row_elements::ClusterSpec;
use crate::panels::chats::row_elements::own_action_buttons;
use crate::panels::chats::row_elements::report;
use crate::sidebar::ICON_SMALL;
use crate::sidebar::{RowAction, RowHandler};

pub(super) fn dismiss_control(
    row: &Row,
    (handler, palette): (&RowHandler, &Palette),
) -> Option<Tooltip> {
    let verb = RowVerb::dismissal_of(row)?;
    let id = format!("dismiss-{}", row.id.as_str());
    let click = report(handler, RowAction::Intent(verb.intent(row)?));
    let dismiss = glyph_button((id.clone(), IconName::XBold), click, palette)
        .debug_selector(|| "operation-dismiss".into());
    Some(Tooltip::new(
        SharedString::from(id),
        verb.tooltip(row),
        dismiss,
    ))
}

pub(super) fn retry_control(
    row: &Row,
    (handler, palette): (&RowHandler, &Palette),
) -> Option<AnyElement> {
    let Some(verb) = RowVerb::retry_of(row) else {
        return own_retry(row, (handler, palette));
    };
    let click = RowAction::Intent(verb.intent(row)?);
    Some(retry_button(row, click, (handler, palette)))
}

fn retry_button(
    row: &Row,
    click: RowAction,
    (handler, palette): (&RowHandler, &Palette),
) -> AnyElement {
    let id = format!("retry-{}", row.id.as_str());
    let click = report(handler, click);
    let retry = glyph_button((id.clone(), IconName::ArrowClockwiseBold), click, palette)
        .debug_selector(|| "operation-retry".into());
    let named = RowVerb::Retry.tooltip(row);
    Tooltip::new(SharedString::from(id), named, retry).into_any_element()
}

fn own_retry(
    row: &Row,
    (handler, palette): (&RowHandler, &Palette),
) -> Option<AnyElement> {
    let spec = ClusterSpec {
        row,
        group: SharedString::from(format!("operation-{}", row.id.as_str())),
        unfolded: 1.0,
        palette,
        handler: Rc::clone(handler),
    };
    let buttons = own_action_buttons(&spec);
    let shown = div().flex().items_center().children(buttons);
    (!row.actions.is_empty()).then(|| {
        shown
            .debug_selector(|| "operation-actions".into())
            .into_any_element()
    })
}

pub(super) fn glyph_button(
    (id, icon): (String, IconName),
    click: impl Fn(&ClickEvent, &mut Window, &mut App) + 'static,
    palette: &Palette,
) -> Stateful<Div> {
    let strong = palette.foreground();
    div()
        .id(ElementId::from(SharedString::from(id)))
        .cursor_pointer()
        .text_color(palette.muted_foreground())
        .hover(move |style| style.text_color(strong))
        .child(Icon::new(icon).size(ICON_SMALL))
        .click_target()
        .on_click(click)
}

pub(super) fn sending(command: Command) -> RowAction {
    RowAction::Intent(Intent::Send(command))
}

#[cfg(test)]
mod tests {
    use sidebar::{Operation, OperationPhase};
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::{chat, recording_handler};

    fn failed() -> Row {
        let mut row = chat("x");
        let phase = OperationPhase::Failed {
            reason: "no".into(),
        };
        row.operation = Some(Operation {
            label: "x".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    fn kept() -> Row {
        let mut row = failed();
        if let Some(operation) = row.operation.as_mut() {
            operation.dismissible = false;
        }
        row
    }

    #[test]
    fn a_dismissible_failure_offers_its_x_and_no_retry_without_actions() {
        let (handler, _) = recording_handler();
        let palette = Theme::default().palette(Surface::Chrome);
        for (row, offered) in [(failed(), true), (kept(), false)] {
            let x = dismiss_control(&row, (&handler, &palette));
            assert_eq!(x.is_some(), offered);
            assert!(retry_control(&row, (&handler, &palette)).is_none());
        }
    }
}
