use gpui::{
    App, InteractiveElement, IntoElement, ParentElement, RenderOnce, StatefulInteractiveElement,
    Styled, Window, div, px,
};
use sidebar::{Command, Intent, ProjectId};
use ui::{ClickTarget as _, Icon, IconName, Surface, Theme};

use crate::panels::chats::row_elements::{
    hovered_by, report, row_hover, row_shell, row_wash, wash_share,
};
use crate::sidebar::{ICON_LARGE, SCALED_BODY, row_pitch};
use crate::sidebar::{RowAction, RowHandler};

const LABEL_NUDGE: f32 = 1.0;
const PREFIX: &str = "foot-new-thread-";

#[derive(IntoElement)]
pub(crate) struct TreeFoot {
    pub(crate) project: ProjectId,
    pub(crate) handler: RowHandler,
    pub(crate) share: f32,
}

impl RenderOnce for TreeFoot {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let selector = format!("{PREFIX}{}", self.project.as_str());
        let id = gpui::ElementId::Name(selector.clone().into());
        let hover = row_hover(&id, window, cx);
        let wash = row_wash(&palette).opacity(wash_share(&hover, window, cx));
        let shell = row_shell(id, 0, &palette).flex_none().bg(wash);
        let action = RowAction::Intent(Intent::Send(Command::NewThread(self.project)));
        let label = div()
            .relative()
            .top(px(LABEL_NUDGE))
            .text_size(SCALED_BODY)
            .child("New thread");
        let slot = format!("foot-slot-{}", selector.trim_start_matches(PREFIX));
        let row = hovered_by(shell, &hover)
            .debug_selector(move || selector)
            .cursor_pointer()
            .child(Icon::new(IconName::Plus).size(ICON_LARGE))
            .child(label)
            .click_target()
            .on_click(report(&self.handler, action));
        div()
            .debug_selector(move || slot)
            .flex()
            .flex_col()
            .flex_none()
            .h(px(row_pitch(Theme::app(cx).ui_scale()) * self.share))
            .overflow_hidden()
            .opacity(self.share)
            .child(row)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Context, Entity, Render, TestAppContext, VisualTestContext, px};
    use sidebar::DockSide;

    use super::*;
    use crate::sidebar::{ROW_MARGIN_X, Sidebar};
    use crate::test_support::prelude::*;
    use crate::test_support::{press, recording_handler};

    struct Foot {
        handler: RowHandler,
    }

    impl Render for Foot {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let foot = TreeFoot {
                project: ProjectId::from("inv"),
                handler: Rc::clone(&self.handler),
                share: 1.0,
            };
            div().flex().flex_col().child(foot)
        }
    }

    fn foot_in_a_300px_column(cx: &mut TestAppContext) -> &mut VisualTestContext {
        let (handler, _) = recording_handler();
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (_, cx) = cx.add_window_view(|_, _| Foot { handler });
        cx.simulate_resize(gpui::size(px(300.0), px(200.0)));
        cx.run_until_parked();
        cx
    }

    type Case = (&'static str, &'static [&'static str], Option<&'static str>);

    const CASES: &[Case] = &[
        ("a thread in a folder", &[], Some("child")),
        ("a folder", &["child"], Some("folder")),
        ("a thread", &["folder", "child"], Some("working")),
        (
            "a repository alone",
            &["main", "chat", "working", "folder", "child"],
            Some("demo"),
        ),
        (
            "an empty space",
            &["demo", "main", "chat", "working", "folder", "child"],
            None,
        ),
    ];

    fn edges(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        row: &str,
    ) -> (f32, f32) {
        let bounds = sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from(row)));
        let bounds = bounds.unwrap_or_default();
        (f32::from(bounds.top()), f32::from(bounds.bottom()))
    }

    fn foot_top(cx: &mut VisualTestContext) -> f32 {
        let foot = cx.debug_bounds("foot-new-thread-inv").unwrap_or_default();
        f32::from(foot.top())
    }

    fn assert_spaced(
        cx: &mut TestAppContext,
        side: DockSide,
        case: Case,
    ) {
        let (name, gone, last) = case;
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| this.dock_to(side, cx));
        cx.run_until_parked();
        let ordinary = edges(&sidebar, cx, "chat").0 - edges(&sidebar, cx, "main").1;
        let first = edges(&sidebar, cx, "demo").0;
        for row in gone {
            let removal = Command::CommitRemoval(RowId::from(*row));
            sidebar.update(cx, |this, cx| this.send(removal, cx));
        }
        cx.run_until_parked();
        let wanted = last.map_or(first, |row| edges(&sidebar, cx, row).1 + ordinary);
        assert_eq!(foot_top(cx), wanted, "after {name}, docked {side:?}");
    }

    #[gpui::test]
    fn new_thread_is_spaced_like_any_other_row(cx: &mut TestAppContext) {
        let sides = [DockSide::Left, DockSide::Right];
        for (side, case) in sides
            .into_iter()
            .flat_map(|side| CASES.iter().map(move |case| (side, *case)))
        {
            assert_spaced(cx, side, case);
        }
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
