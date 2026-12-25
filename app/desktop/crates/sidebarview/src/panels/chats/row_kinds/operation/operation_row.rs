use std::rc::Rc;

use gpui::{
    AnyElement, App, Div, ElementId, InteractiveElement, IntoElement, ParentElement, Pixels,
    RenderOnce, SharedString, Stateful, Styled, Window, div, px,
};
use sidebar::{Operation, OperationPhase, Row, RowKind};
use ui::{Palette, Surface, Theme, Tooltip, text_size};

use crate::panels::RowBounds;
use crate::panels::chats::reorder::{drop_target, tracked};
use crate::panels::chats::row_elements::owner_discards_failure;
use crate::panels::chats::row_elements::row_shell;
use crate::panels::chats::row_elements::spinner_of;
use crate::panels::chats::row_elements::{hovered_by, row_hover, row_wash, wash_share};
use crate::panels::chats::row_kinds::operation::failure_buttons::{dismiss_control, retry_control};
use crate::panels::chats::row_kinds::operation::reason::{MAX_REASON_LINES, failed_reason};
use crate::panels::chats::row_kinds::tree_row::clicks::pick_on_click;
use crate::panels::chats::row_kinds::tree_row::clicks::with_menu;
use crate::sidebar::RowHandler;
use crate::sidebar::{REASON_LINE, ROW_HEIGHT, SCALED_SMALL, SPACE_SM};

const LABEL_MAX_WIDTH: Pixels = px(96.0);

const DISABLED_OPACITY: f32 = 0.6;

const LINE_HEIGHT: f32 = ROW_HEIGHT - 4.0;

#[derive(IntoElement)]
pub(crate) struct OperationRow {
    pub(crate) row: Row,
    pub(crate) handler: RowHandler,
    pub(crate) lines: u8,
    pub(crate) bounds: Option<RowBounds>,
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
            OperationPhase::Failed { .. } => failure(&self.row, (&self.handler, palette)),
        };
        let lines = failed_reason(&operation).map_or(0, |_| self.lines);
        let shell = row_shell(id.clone(), self.row.depth, palette);
        let shell = answering_menu(shell, &self.row, &self.handler);
        let shell = self.standing(shell, &id, (window, cx));
        let shell = self.receiving(shell);
        let mono = Theme::of(window, cx).mono_family();
        let heading = heading(&operation, tail, (mono, palette));
        let explained = explained_failure(&self.row, lines, palette);
        under_heading(shell, heading, (explained, lines)).into_any_element()
    }
}

impl OperationRow {
    pub(crate) fn element(
        row: Row,
        handler: RowHandler,
        (lines, bounds): (u8, Option<RowBounds>),
    ) -> AnyElement {
        let drawn = Self {
            row,
            handler,
            lines,
            bounds,
        };
        drawn.into_any_element()
    }

    fn receiving(
        &self,
        shell: Stateful<Div>,
    ) -> Stateful<Div> {
        let Some(bounds) = &self.bounds else {
            return shell;
        };
        let shell = drop_target(shell, &self.row.id, &self.handler);
        tracked(shell, &self.row.id, bounds)
    }

    fn standing(
        &self,
        shell: Stateful<Div>,
        id: &ElementId,
        (window, cx): (&mut Window, &mut App),
    ) -> Stateful<Div> {
        if !is_failed_container(&self.row) {
            return shell.opacity(DISABLED_OPACITY);
        }
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let hover = row_hover(id, window, cx);
        let wash = row_wash(palette).opacity(wash_share(&hover, window, cx));
        let shell = hovered_by(shell.bg(wash), &hover);
        pick_on_click(shell, self.row.id.clone(), Rc::clone(&self.handler))
    }
}

fn heading(
    operation: &Operation,
    tail: impl IntoElement,
    (mono, palette): (&'static str, &Palette),
) -> Div {
    let detail = operation.detail.clone();
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(SPACE_SM)
        .child(label(operation.label.clone(), mono, palette))
        .children(detail.map(|detail| progress(detail, palette)))
        .child(tail)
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
        .text_size(SCALED_SMALL)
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
        .text_size(SCALED_SMALL)
        .text_color(palette.muted_foreground())
        .child(detail)
}

fn failure(
    row: &Row,
    (handler, palette): (&RowHandler, &Palette),
) -> Div {
    let dismiss = dismiss_control(row, (handler, palette));
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(SPACE_SM)
        .text_size(SCALED_SMALL)
        .child(div().text_color(palette.destructive()).child("failed"))
        .children(retry_control(row, (handler, palette)))
        .children(dismiss)
}

pub(crate) fn under_heading(
    shell: Stateful<Div>,
    heading: Div,
    (explained, lines): (Option<Tooltip>, u8),
) -> Stateful<Div> {
    shell
        .flex_col()
        .items_stretch()
        .justify_center()
        .gap(px(0.0))
        .h(text_size::of(ROW_HEIGHT + f32::from(lines) * REASON_LINE))
        .child(heading.h(text_size::of(LINE_HEIGHT)))
        .children(explained)
}

pub(crate) fn explained_failure(
    row: &Row,
    lines: u8,
    palette: &Palette,
) -> Option<Tooltip> {
    let reason = row.operation.as_ref().and_then(failed_reason)?;
    let text = div()
        .debug_selector(|| "operation-reason".into())
        .w_full()
        .flex_none()
        .h(text_size::of(f32::from(lines) * REASON_LINE))
        .line_height(text_size::of(REASON_LINE))
        .line_clamp(MAX_REASON_LINES)
        .text_ellipsis()
        .text_size(SCALED_SMALL)
        .text_color(palette.muted_foreground())
        .child(reason.to_owned());
    let id = SharedString::from(format!("reason-{}", row.id.as_str()));
    Some(Tooltip::new(id, reason.to_owned(), text))
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use crate::sidebar::RowAction;

    use gpui::{TestAppContext, VisualTestContext};

    use super::*;
    use crate::panels::chats::row_kinds::operation::reason::{ReasonFit, ReasonLines};
    use sidebar::{Command, Intent, Operation, OperationId, RowId};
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
            lines: 1,
            bounds: None,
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

    type Built = (fn() -> Row, bool);

    #[gpui::test]
    fn a_row_its_owner_can_discard_draws_no_second_x(cx: &mut TestAppContext) {
        let cases: [Built; 2] = [(discardable, false), (unnamed, true)];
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
        let cases: [Menus; 2] = [(folder, 1), (unnamed, 0)];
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
            lines: 1,
            bounds: None,
        });
        assert_eq!(f32::from(bounds.size.height), 40.0);
    }

    #[gpui::test]
    fn a_pending_title_starts_where_the_landed_one_will(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let cx = mount(cx, move |_, _| OperationRow {
            row: row_with(OperationPhase::Running),
            handler: Rc::clone(&handler),
            lines: 1,
            bounds: None,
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
            lines: 1,
            bounds: None,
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
            lines: 1,
            bounds: None,
        });
        assert_eq!(f32::from(bounds.size.height), 0.0);
    }

    const LONG: &str = "Crowbar couldn't find the claude program. Install it and make sure it's on your PATH, then try again.";

    fn drawn_across<'a>(
        cx: &'a mut TestAppContext,
        (width, font): (f32, f32),
        reason: &'static str,
    ) -> &'a mut VisualTestContext {
        let (handler, _) = recording_handler();
        let cx = mount(cx, move |_, cx| {
            across((width, reason), Rc::clone(&handler), cx)
        });
        cx.update(|window, cx| {
            Theme::default().with_ui_font_size(font).install(cx);
            window.set_rem_size(Theme::app(cx).rem_size());
            window.refresh();
        });
        cx.run_until_parked();
        cx
    }

    fn across(
        (width, reason): (f32, &str),
        handler: RowHandler,
        cx: &App,
    ) -> Div {
        let row = row_with(OperationPhase::Failed {
            reason: reason.into(),
        });
        let fit = ReasonFit::of(width, cx);
        let lines = ReasonLines::default().of((&row, row.depth), fit, cx);
        div().w(px(width)).child(OperationRow {
            row,
            handler,
            lines,
            bounds: None,
        })
    }

    const SHORT: &str = "no";

    type Told = (f32, f32, &'static str, u8, u8);

    const TOLD: [Told; 4] = [
        (250.0, 15.0, LONG, 4, 7),
        (294.0, 15.0, LONG, 3, 7),
        (250.0, 24.0, LONG, 4, 11),
        (250.0, 15.0, SHORT, 1, 1),
    ];

    #[gpui::test]
    fn a_reason_is_laid_out_whole_and_leaves_no_blank_line(cx: &mut TestAppContext) {
        for (width, font, reason, least, most) in TOLD {
            let cx = drawn_across(&mut *cx, (width, font), reason);
            let drawn = cx.debug_bounds("operation-reason").expect("the reason");
            let scale = Theme::default().with_ui_font_size(font).ui_scale();
            let lines = f32::from(drawn.size.height) / (16.0 * scale);
            let lines = lines.round();
            let wanted = f32::from(least)..=f32::from(most);
            assert!(wanted.contains(&lines), "{width} {font}: {lines}");
        }
    }
}
