use std::rc::Rc;

use gpui::{
    AnyElement, Context, Div, ElementId, InteractiveElement, IntoElement, ParentElement,
    SharedString, Stateful, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{HitTarget, Intent, Project, ProjectTree, Row, VisibleRow};
use ui::{ClickTarget as _, Icon, IconName, Surface, Theme};

use crate::column::overview::Overview;
use crate::column::overview::host::{HostAction, action_row, note};
use crate::column::overview::space::SpaceRef;
use crate::column::overview::space::tail::tail_line::UNDER_ITS_SPACE;
use crate::column::overview::space::tail::{Tail, TailLine};
use crate::panels::{OperationRow, TreeRow, removing_element, row_shell, washed_on_hover};
use crate::sidebar::{ICON_MEDIUM, RowAction, RowHandler, SCALED_SMALL, Sidebar};

fn reference(project: &Project) -> SpaceRef {
    (project.host.clone(), project.id.clone())
}

impl Sidebar {
    pub(super) fn tail_line(
        &mut self,
        (tail, at): (&Tail, usize),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let line = tail.lines.get(at)?;
        let content = match line {
            TailLine::Gap => None,
            TailLine::Space { nth } => Some(self.space_head(&tail.space(*nth)?.0, window, cx)),
            TailLine::Notice { nth } => Self::notice_line(tail.space(*nth)?, window, cx),
            TailLine::Operation { nth } => Self::operation_line(tail.space(*nth)?, window, cx),
            TailLine::Row {
                nth,
                visible,
                reason_lines,
            } => self.row_line(tail.space(*nth)?, (visible, *reason_lines), cx),
            TailLine::HostNote(text) => Some(Self::note_line(text, window, cx)),
            TailLine::HostAction(action) => Some(Self::action_line(action, window, cx)),
        };
        let content = content.map(|content| self.leaving_line(line.space_nth(), content));
        let line = div()
            .flex()
            .flex_col()
            .flex_none()
            .w_full()
            .h(px(line.height(Theme::of(window, cx).ui_scale())));
        Some(line.children(content).into_any_element())
    }

    fn leaving_line(
        &self,
        nth: Option<usize>,
        content: AnyElement,
    ) -> AnyElement {
        let leaving = self.overview.as_ref().and_then(Overview::exit_shares);
        let Some((shares, nth)) = leaving.zip(nth) else {
            return content;
        };
        let (alpha, drop) = shares.other(nth);
        div()
            .relative()
            .flex()
            .flex_col()
            .top(px(drop))
            .opacity(alpha)
            .child(content)
            .into_any_element()
    }

    fn row_line(
        &self,
        space: &(Project, ProjectTree),
        (visible, lines): (&VisibleRow, u8),
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let (project, tree) = space;
        let mut row = tree.rows.get(visible.index)?.clone();
        row.depth += UNDER_ITS_SPACE;
        let selector = format!("tail-row-{}", row.id.as_str());
        let target = (!row.is_container()).then_some(HitTarget::Opens);
        let handler = Self::pick_handler((reference(project), target), cx);
        let element = self.other_row((row, visible), (handler, lines));
        let line = div().debug_selector(move || selector).flex().flex_col();
        Some(line.child(element).into_any_element())
    }

    fn other_row(
        &self,
        (row, visible): (Row, &VisibleRow),
        (handler, lines): (RowHandler, u8),
    ) -> AnyElement {
        if let Some(hold) = visible.removal.clone() {
            return removing_element((row, hold), self.clock.now(), handler);
        }
        if row.draws_as_operation() {
            return OperationRow::element(row, handler, (lines, None));
        }
        let expansion = visible.expansion;
        let mut drawn = TreeRow::picked((row, expansion), handler, self.row_bounds.clone());
        drawn.reason_lines = lines;
        drawn.inside = visible.inside;
        drawn.into_any_element()
    }

    fn pick_handler(
        (space, target): (SpaceRef, Option<HitTarget>),
        cx: &mut Context<'_, Self>,
    ) -> RowHandler {
        let entity = cx.entity();
        Rc::new(move |action, window, cx| {
            let (space, target) = (space.clone(), target.clone());
            entity.update(cx, |this, cx| match action {
                RowAction::Open(row) => this.pick_row(space, (row, target), cx),
                other => this.act(other, window, cx),
            });
        })
    }

    fn picked_line(
        id: String,
        space: SpaceRef,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Stateful<Div> {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let selector = id.clone();
        let shell = row_shell(ElementId::from(SharedString::from(id)), 1, &palette);
        washed_on_hover(shell, &palette)
            .debug_selector(move || selector)
            .flex_none()
            .cursor_pointer()
            .click_target()
            .on_click(cx.listener(move |this, _, _, cx| this.pick_listed(space.clone(), cx)))
    }

    fn notice_line(
        (project, tree): &(Project, ProjectTree),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let text = tree.notice.clone()?.text();
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let warning = Icon::new(IconName::WarningCircle)
            .size(ICON_MEDIUM)
            .color(palette.warning());
        let text = div()
            .flex_1()
            .min_w_0()
            .truncate()
            .text_size(SCALED_SMALL)
            .text_color(palette.muted_foreground())
            .child(text);
        let id = format!("tail-notice-{}", project.id.as_str());
        let line = Self::picked_line(id, reference(project), window, cx);
        Some(line.child(warning).child(text).into_any_element())
    }

    fn operation_line(
        (project, tree): &(Project, ProjectTree),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let text = tree.operation.as_ref()?.text();
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let text = div()
            .flex_1()
            .min_w_0()
            .truncate()
            .text_size(SCALED_SMALL)
            .text_color(palette.muted_foreground())
            .child(text);
        let id = format!("tail-operation-{}", project.id.as_str());
        let line = Self::picked_line(id, reference(project), window, cx);
        Some(line.child(text).into_any_element())
    }

    fn note_line(
        text: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let muted = Theme::of(window, cx)
            .palette(Surface::Chrome)
            .muted_foreground();
        let said = note(text.to_owned(), muted).truncate();
        said.debug_selector(|| "overview-host-note".into())
            .into_any_element()
    }

    fn action_line(
        action: &HostAction,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let command = action.command();
        action_row(action.row(), &Theme::of(window, cx))
            .on_click(cx.listener(move |this, _, window, cx| {
                this.apply(Intent::Send(command.clone()), window, cx);
            }))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::VisualTestContext;
    use sidebar::{Notice, Operation, OperationId, OperationPhase, Row, RowKind, SpaceOperation};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn pending() -> Row {
        let mut row = Row::new("far-pending", RowKind::Chat, 1, "");
        row.operation = Some(Operation {
            label: "New thread".into(),
            phase: OperationPhase::Running,
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    fn top(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> f32 {
        f32::from(cx.debug_bounds(selector).expect(selector).top())
    }

    #[gpui::test]
    fn every_line_takes_exactly_its_declared_height(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let thread = |id: &str| Row::new(id, RowKind::Chat, 0, "Talk");
        recorder.fill(
            "website",
            vec![thread("far-first"), pending(), thread("far-last")],
        );
        recorder.notice("website", Notice::Project);
        sidebar.update(cx, Sidebar::data_changed);
        press(cx, "space-button");
        let head = top(cx, "space-row-website");
        assert_eq!(top(cx, "tail-notice-website") - head, 40.0);
        assert_eq!(top(cx, "tail-row-far-first") - head, 78.0);
        assert_eq!(top(cx, "tail-row-far-last") - head, 158.0);
        assert_eq!(top(cx, "space-row-api") - head, 206.0);
    }

    #[gpui::test]
    fn a_far_spaces_pending_operation_is_a_line_under_its_head(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let (id, running) = (OperationId::from("op"), OperationPhase::Running);
        let operation = SpaceOperation::new(id, "Import".into(), running);
        recorder.operation("website", operation);
        sidebar.update(cx, Sidebar::data_changed);
        press(cx, "space-button");
        let head = top(cx, "space-row-website");
        assert_eq!(top(cx, "tail-operation-website") - head, 40.0);
    }
}
