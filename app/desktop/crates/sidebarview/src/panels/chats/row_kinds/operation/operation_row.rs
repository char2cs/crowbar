use std::rc::Rc;

use gpui::{
    AnyElement, App, ClickEvent, Div, ElementId, InteractiveElement, IntoElement, ParentElement,
    Pixels, RenderOnce, SharedString, Stateful, StatefulInteractiveElement, Styled, Window, div,
    px,
};
use sidebar::{Command, Intent, OperationId, OperationPhase, Row, RowKind};
use ui::{ClickTarget as _, Icon, IconName, Palette, Surface, Theme, Tooltip};

use crate::panels::chats::row_elements::ClusterSpec;
use crate::panels::chats::row_elements::own_action_buttons;
use crate::panels::chats::row_elements::owner_discards_failure;
use crate::panels::chats::row_elements::report;
use crate::panels::chats::row_elements::row_shell;
use crate::panels::chats::row_elements::spinner_of;
use crate::panels::chats::row_elements::{hovered_by, row_hover, row_wash, wash_share};
use crate::panels::chats::row_kinds::tree_row::clicks::pick_on_click;
use crate::panels::chats::row_kinds::tree_row::clicks::with_menu;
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
            OperationPhase::Failed { reason } => {
                failure(&self.row, reason, (&self.handler, palette))
            },
        };
        let shell = row_shell(id.clone(), self.row.depth, palette);
        let shell = answering_menu(shell, &self.row, &self.handler);
        standing(shell, (&self.row, &self.handler, id), (window, cx))
            .child(label(
                operation.label,
                Theme::of(window, cx).mono_family(),
                palette,
            ))
            .children(operation.detail.map(|detail| progress(detail, palette)))
            .child(tail)
            .into_any_element()
    }
}

fn standing(
    shell: Stateful<Div>,
    (row, handler, id): (&Row, &RowHandler, ElementId),
    (window, cx): (&mut Window, &mut App),
) -> Stateful<Div> {
    if !is_failed_container(row) {
        return shell.opacity(DISABLED_OPACITY);
    }
    let palette = &Theme::of(window, cx).palette(Surface::Chrome);
    let hover = row_hover(&id, window, cx);
    let wash = row_wash(palette).opacity(wash_share(&hover, window, cx));
    let shell = hovered_by(shell.bg(wash), &hover);
    pick_on_click(shell, row.id.clone(), Rc::clone(handler))
}

fn is_failed_container(row: &Row) -> bool {
    let failed = row
        .operation
        .as_ref()
        .is_some_and(|operation| matches!(operation.phase, OperationPhase::Failed { .. }));
    failed && row.is_container()
}

fn answering_menu(
    shell: Stateful<Div>,
    row: &Row,
    handler: &RowHandler,
) -> Stateful<Div> {
    let removes_thread = row.kind == RowKind::Chat && owner_discards_failure(row);
    if row.cancellable_operation().is_none() && !removes_thread {
        return shell;
    }
    with_menu(shell, &row.id, handler)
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

fn progress(
    detail: String,
    palette: &Palette,
) -> Div {
    div()
        .debug_selector(|| "operation-detail".into())
        .max_w(LABEL_MAX_WIDTH)
        .truncate()
        .text_size(TEXT_SMALL)
        .text_color(palette.muted_foreground())
        .child(detail)
}

fn failure(
    row: &Row,
    reason: &str,
    (handler, palette): (&RowHandler, &Palette),
) -> Div {
    let dismiss = dismiss_control(row, (handler, palette));
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(SPACE_SM)
        .text_size(TEXT_SMALL)
        .child(div().text_color(palette.destructive()).child("failed"))
        .child(explained_reason(row, reason, palette))
        .children(retry_control(row, (handler, palette)))
        .children(dismiss)
}

fn explained_reason(
    row: &Row,
    reason: &str,
    palette: &Palette,
) -> Tooltip {
    let text = div()
        .debug_selector(|| "operation-reason".into())
        .max_w(LABEL_MAX_WIDTH)
        .truncate()
        .text_color(palette.muted_foreground())
        .child(reason.to_owned());
    let id = SharedString::from(format!("reason-{}", row.id.as_str()));
    Tooltip::new(id, reason.to_owned(), text)
}

fn dismiss_control(
    row: &Row,
    (handler, palette): (&RowHandler, &Palette),
) -> Option<Tooltip> {
    row.operation.as_ref().filter(|held| held.dismissible)?;
    if owner_discards_failure(row) {
        return None;
    }
    let id = format!("dismiss-{}", row.id.as_str());
    let command = Command::Dismiss(row.id.clone());
    let click = report(handler, sending(command));
    let dismiss = glyph_button((id.clone(), IconName::XBold), click, palette)
        .debug_selector(|| "operation-dismiss".into());
    Some(Tooltip::new(SharedString::from(id), "Dismiss", dismiss))
}

fn retry_control(
    row: &Row,
    (handler, palette): (&RowHandler, &Palette),
) -> Option<AnyElement> {
    let operation = row.operation.as_ref()?;
    match operation.id.clone() {
        Some(id) => Some(retry_button(row, id, (handler, palette))),
        None => own_retry(row, (handler, palette)),
    }
}

fn retry_button(
    row: &Row,
    operation: OperationId,
    (handler, palette): (&RowHandler, &Palette),
) -> AnyElement {
    let id = format!("retry-{}", row.id.as_str());
    let command = Command::RetryOperation(operation);
    let click = report(handler, sending(command));
    let retry = glyph_button((id.clone(), IconName::ArrowClockwiseBold), click, palette)
        .debug_selector(|| "operation-retry".into());
    let named = format!("Retry {}", row.shown_label());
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
    use std::cell::RefCell;

    use gpui::{TestAppContext, VisualTestContext};

    use super::*;
    use sidebar::{Operation, RowId};
    use slotview::Action;

    use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X};

    use crate::test_support::{
        chat, context_press, hover, measure, mount, press, recording_handler,
    };

    const INSIDE: f32 = 7.0;

    fn row_with(phase: OperationPhase) -> Row {
        let mut row = chat("x");
        row.operation = Some(Operation {
            label: "New thread".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    const RETRY: &str = r#"[{"id":"git.retry","placement":"hover","on":"always","label":"Retry","icon":"arrow-clockwise"}]"#;

    fn refused() -> OperationPhase {
        OperationPhase::Failed {
            reason: "no".into(),
        }
    }

    fn named() -> Row {
        let mut row = row_with(refused());
        if let Some(operation) = row.operation.as_mut() {
            operation.id = Some(OperationId::from("op"));
        }
        row.actions = retry_actions();
        row
    }

    fn unnamed() -> Row {
        let mut row = row_with(refused());
        row.actions = retry_actions();
        row
    }

    fn retry_actions() -> Vec<Action> {
        let declared = Action::read_all(RETRY).unwrap_or_default();
        let owned = declared.into_iter().map(|it| it.of_extension("git", "Git"));
        owned.collect()
    }

    #[gpui::test]
    fn a_failure_with_nothing_to_dismiss_draws_no_x_and_keeps_its_owners_actions(
        cx: &mut TestAppContext
    ) {
        let mut row = unnamed();
        if let Some(operation) = row.operation.as_mut() {
            operation.dismissible = false;
        }
        let (_, cx) = drawn(cx, row);
        assert!(cx.debug_bounds("operation-dismiss").is_none());
        assert!(cx.debug_bounds("operation-actions").is_some());
    }

    type Press = (&'static str, fn() -> Row, &'static str, fn() -> Command);

    const PRESSES: &[Press] = &[
        ("its operation is retried", named, "operation-retry", || {
            Command::RetryOperation(OperationId::from("op"))
        }),
        ("its own action runs", unnamed, "operation-actions", || {
            Command::RunRowAction {
                row: RowId::from("chat"),
                extension: "git".into(),
                action: "git.retry".into(),
            }
        }),
        ("it is dismissed", named, "operation-dismiss", || {
            Command::Dismiss(RowId::from("chat"))
        }),
    ];

    type Seen = Rc<RefCell<Vec<RowAction>>>;

    fn drawn(
        cx: &mut TestAppContext,
        row: Row,
    ) -> (Seen, &mut VisualTestContext) {
        let (handler, seen) = recording_handler();
        let cx = mount(cx, move |_, _| OperationRow {
            row: row.clone(),
            handler: Rc::clone(&handler),
        });
        (seen, cx)
    }

    #[gpui::test]
    fn a_failed_row_sends_what_its_buttons_say(cx: &mut TestAppContext) {
        for (name, build, button, command) in PRESSES {
            let (seen, cx) = drawn(&mut *cx, build());
            press(cx, button);
            let wanted = RowAction::Intent(Intent::Send(command()));
            assert_eq!(*seen.borrow(), [wanted], "{name}");
        }
    }

    const DISCARD: &str = r#"[
        {"id":"git.retry","placement":"hover","on":"always","label":"Retry","icon":"arrow-clockwise"},
        {"id":"git.discard","placement":"hover","on":"always","label":"Discard","icon":"x"}
    ]"#;

    fn discardable() -> Row {
        let mut row = row_with(refused());
        let declared = Action::read_all(DISCARD).unwrap_or_default();
        let owned = declared.into_iter().map(|it| it.of_extension("git", "Git"));
        row.actions = owned.collect();
        row
    }

    #[gpui::test]
    fn a_row_its_owner_can_discard_draws_no_second_x(cx: &mut TestAppContext) {
        let cases: [(fn() -> Row, bool); 2] = [(discardable, false), (unnamed, true)];
        for (build, dismiss) in cases {
            let (_, cx) = drawn(&mut *cx, build());
            assert_eq!(cx.debug_bounds("operation-dismiss").is_some(), dismiss);
        }
    }

    #[gpui::test]
    fn a_failed_thread_without_an_x_of_its_own_answers_a_right_click(cx: &mut TestAppContext) {
        let (seen, cx) = drawn(cx, discardable());
        context_press(cx, "row-label");
        assert!(matches!(seen.borrow().as_slice(), [RowAction::Menu { .. }]));
    }

    const HINTS: &[(&str, &str)] = &[
        ("operation-retry", "tooltip-retry-chat"),
        ("operation-dismiss", "tooltip-dismiss-chat"),
        ("operation-reason", "tooltip-reason-chat"),
    ];

    #[gpui::test]
    fn every_control_and_the_reason_of_a_failed_row_say_what_they_are(cx: &mut TestAppContext) {
        for (target, tooltip) in HINTS {
            let (_, cx) = drawn(&mut *cx, named());
            hover(cx, target);
            assert!(cx.debug_bounds(tooltip).is_some(), "{target}");
        }
    }

    #[gpui::test]
    fn only_a_failed_row_without_a_thread_answers_a_click(cx: &mut TestAppContext) {
        let folder = || {
            let mut row = unnamed();
            row.kind = RowKind::Folder;
            row
        };
        let cases: [(fn() -> Row, usize); 2] = [(folder, 1), (unnamed, 0)];
        for (build, opens) in cases {
            let (seen, cx) = drawn(&mut *cx, build());
            press(cx, "row-label");
            let opened = seen
                .borrow()
                .iter()
                .filter(|sent| matches!(sent, RowAction::Open(_)))
                .count();
            assert_eq!(opened, opens);
        }
    }

    fn busy(kind: RowKind) -> Row {
        let mut row = row_with(OperationPhase::Running);
        row.kind = kind;
        if let Some(operation) = row.operation.as_mut() {
            operation.id = Some(OperationId::from("op"));
        }
        row
    }

    type Menus = (fn() -> Row, usize);

    #[gpui::test]
    fn only_a_row_with_an_operation_to_cancel_answers_a_right_click(cx: &mut TestAppContext) {
        let folder = || busy(RowKind::Folder);
        let thread = || busy(RowKind::Chat);
        let unnamed = || row_with(OperationPhase::Running);
        let cases: [Menus; 3] = [(folder, 1), (thread, 1), (unnamed, 0)];
        for (build, menus) in cases {
            let (seen, cx) = drawn(&mut *cx, build());
            context_press(cx, "row-label");
            assert_eq!(seen.borrow().len(), menus);
        }
    }

    fn telling(detail: Option<String>) -> Row {
        let mut row = row_with(OperationPhase::Running);
        if let Some(operation) = row.operation.as_mut() {
            operation.detail = detail;
        }
        row
    }

    #[gpui::test]
    fn progress_is_drawn_on_one_line_of_the_running_row(cx: &mut TestAppContext) {
        let cases = [
            ("absent", None),
            ("present", Some("42% · cloning".to_owned())),
            ("very long", Some("cloning ".repeat(80))),
        ];
        for (name, detail) in cases {
            let (_, cx) = drawn(&mut *cx, telling(detail.clone()));
            let drawn = cx.debug_bounds("operation-detail");
            assert_eq!(drawn.is_some(), detail.is_some(), "{name}");
            let width = drawn.map_or(0.0, |bounds| f32::from(bounds.size.width));
            assert!(width <= f32::from(LABEL_MAX_WIDTH), "{name}: {width}");
            let height = cx.debug_bounds("probe").unwrap_or_default().size.height;
            assert_eq!(f32::from(height), 40.0, "{name}");
        }
    }

    type Offer = (fn() -> Row, bool, bool);

    #[gpui::test]
    fn each_failed_row_offers_one_way_to_retry(cx: &mut TestAppContext) {
        let running = || row_with(OperationPhase::Running);
        let cases: [Offer; 3] = [
            (named, true, false),
            (unnamed, false, true),
            (running, false, false),
        ];
        for (build, by_id, by_action) in cases {
            let (_, cx) = drawn(&mut *cx, build());
            let retry = cx.debug_bounds("operation-retry").is_some();
            let actions = cx.debug_bounds("operation-actions").is_some();
            assert_eq!((retry, actions), (by_id, by_action));
        }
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
