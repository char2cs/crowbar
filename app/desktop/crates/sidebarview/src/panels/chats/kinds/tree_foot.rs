use gpui::{
    App, InteractiveElement, IntoElement, ParentElement, RenderOnce, StatefulInteractiveElement,
    Styled, Window, div, px,
};
use sidebar::{Command, Intent, ProjectId};
use ui::{Icon, IconName, Surface, Theme};

use crate::panels::chats::parts::{hovered_by, report, row_hover, row_shell, wash_share};
use crate::sidebar::{ICON_LARGE, TEXT_BODY};
use crate::sidebar::{RowAction, RowHandler};

const GAP_ABOVE: f32 = 10.0;
const LABEL_NUDGE: f32 = 1.0;

#[derive(IntoElement)]
pub(crate) struct TreeFoot {
    pub(crate) project: ProjectId,
    pub(crate) handler: RowHandler,
}

impl RenderOnce for TreeFoot {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = Theme::of(cx).palette(Surface::Chrome);
        let selector = format!("foot-new-thread-{}", self.project.as_str());
        let id = gpui::ElementId::Name(selector.clone().into());
        let hover = row_hover(&id, window, cx);
        let wash = palette.sidebar_tab_hover();
        let wash = wash.opacity(wash_share(&hover, window, cx));
        let shell = row_shell(id, 0, &palette).bg(wash);
        let action = RowAction::Intent(Intent::Send(Command::NewThread(self.project)));
        let label = div()
            .relative()
            .top(px(LABEL_NUDGE))
            .text_size(TEXT_BODY)
            .child("New thread");
        let row = hovered_by(shell, &hover)
            .debug_selector(move || selector)
            .cursor_pointer()
            .child(Icon::new(IconName::Plus).size(ICON_LARGE))
            .child(label)
            .on_click(report(&self.handler, action));
        div().pt(px(GAP_ABOVE)).child(row)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Context, Render, TestAppContext, px};

    use super::*;
    use crate::sidebar::ROW_MARGIN_X;
    use crate::test_support::prelude::*;
    use crate::test_support::{measure, press, recording_handler};

    struct Foot {
        handler: RowHandler,
    }

    impl Render for Foot {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            TreeFoot {
                project: ProjectId::from("inv"),
                handler: Rc::clone(&self.handler),
            }
        }
    }

    fn foot_in_a_300px_column(cx: &mut TestAppContext) -> &mut gpui::VisualTestContext {
        let (handler, _) = recording_handler();
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (_, cx) = cx.add_window_view(|_, _| Foot { handler });
        cx.simulate_resize(gpui::size(px(300.0), px(200.0)));
        cx.run_until_parked();
        cx
    }

    #[gpui::test]
    fn new_thread_follows_a_10px_gap_with_no_divider(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let bounds = measure(cx, move |_, _| TreeFoot {
            project: ProjectId::from("inv"),
            handler: Rc::clone(&handler),
        });
        assert_eq!(f32::from(bounds.size.height), 10.0 + 2.0 + 36.0);
    }

    #[gpui::test]
    fn the_foot_is_only_new_thread(cx: &mut TestAppContext) {
        let cx = foot_in_a_300px_column(cx);
        assert!(cx.debug_bounds("foot-more").is_none());
        let row = cx.debug_bounds("foot-new-thread-inv").unwrap_or_default();
        assert_eq!(
            (row.left(), row.right()),
            (px(ROW_MARGIN_X), px(300.0 - ROW_MARGIN_X))
        );
    }

    #[gpui::test]
    fn new_thread_sends_the_command_for_its_space(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::reference());
        press(cx, "foot-new-thread-inv");
        let wanted = Command::NewThread(ProjectId::from("inv"));
        assert_eq!(recorder.sent(), vec![wanted]);
    }
}
