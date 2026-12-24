mod entrance;
mod sheet;

use std::path::PathBuf;
use std::rc::Rc;

use gpui::{
    App, AsyncApp, ClipboardItem, Context, Div, EventEmitter, InteractiveElement as _, IntoElement,
    ParentElement, Pixels, Render, Styled, Task, WeakEntity, Window, div, px, rgba,
};
use ui::{Motion, StageAction, Surface, Theme, ToastContent, ToastKind};

use crate::daemon::backend::notice::crash_panel::entrance::{fading, rising};
use crate::daemon::backend::notice::crash_panel::sheet::{
    card, explanation, failure_line, heading, report_box,
};
use crate::daemon::daemon_link::DaemonLink;

const COPIED: &str = "Diagnostics copied";
const NOT_OPENED: &str = "Could not open the log";
const NO_LOG: &str = "the daemon log's location is unknown";
const DIM: u32 = 0x0000_0040;
const ACTION_GAP: Pixels = px(8.0);
const ACTION_TOP: Pixels = px(4.0);
const TITLEBAR_HEIGHT: f32 = 32.0;

pub(crate) struct CrashPanel {
    report: String,
    link: Rc<DaemonLink>,
    restarting: Option<Task<()>>,
    failure: Option<String>,
}

impl EventEmitter<ToastContent> for CrashPanel {}

impl CrashPanel {
    pub(crate) fn new(
        report: String,
        link: Rc<DaemonLink>,
    ) -> Self {
        Self {
            report,
            link,
            restarting: None,
            failure: None,
        }
    }

    fn copy_report(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        cx.write_to_clipboard(ClipboardItem::new_string(self.report.clone()));
        cx.emit(ToastContent::new(ToastKind::Success, COPIED));
    }

    fn open_log(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let opened = self
            .link
            .log()
            .ok_or_else(|| NO_LOG.to_owned())
            .and_then(|log: PathBuf| {
                platform::reveal_in_file_manager(&log).map_err(|e| e.to_string())
            });
        if let Err(reason) = opened {
            cx.emit(ToastContent::new(ToastKind::Error, reason).titled(NOT_OPENED));
        }
    }

    fn restart(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.failure = None;
        let answered = self.link.restart();
        self.restarting =
            Some(cx.spawn(async move |panel, cx| hear_restart(panel, answered, cx).await));
        cx.notify();
    }

    fn restarted(
        &mut self,
        answer: Result<(), supervisor::Error>,
        cx: &mut Context<'_, Self>,
    ) {
        self.restarting = None;
        self.failure = answer.err().map(|error| error.to_string());
        cx.notify();
    }

    fn actions(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let copy = StageAction::quiet("crash-copy", "Copy diagnostics")
            .compact()
            .on_press(pressing(Self::copy_report, cx));
        let log = StageAction::quiet("crash-log", "Open log")
            .compact()
            .on_press(pressing(Self::open_log, cx));
        let restart = StageAction::primary("crash-restart", "Restart backend")
            .compact()
            .on_press(pressing(Self::restart, cx));
        let restart = match self.restarting {
            Some(_) => restart.loading(),
            None => restart,
        };
        div()
            .flex()
            .items_center()
            .gap(ACTION_GAP)
            .mt(ACTION_TOP)
            .child(copy)
            .child(log)
            .child(div().flex_1())
            .child(restart)
    }

    fn sheet(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let actions = self.actions(cx);
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let failure = self.failure.as_deref();
        card(&palette)
            .child(heading(&theme))
            .child(explanation())
            .child(report_box(&self.report, &theme))
            .children(failure.map(|reason| failure_line(reason, &palette)))
            .child(actions)
    }
}

fn pressing(
    act: fn(&mut CrashPanel, &mut Context<'_, CrashPanel>),
    cx: &mut Context<'_, CrashPanel>,
) -> impl Fn(&mut Window, &mut App) + 'static {
    let heard = cx.listener(move |panel, (), _, cx| act(panel, cx));
    move |window, cx| heard(&(), window, cx)
}

async fn hear_restart(
    panel: WeakEntity<CrashPanel>,
    answered: async_channel::Receiver<Result<(), supervisor::Error>>,
    cx: &mut AsyncApp,
) {
    let answer = answered.recv().await.unwrap_or(Ok(()));
    if panel
        .update(cx, |panel, cx| panel.restarted(answer, cx))
        .is_err()
    {
        tracing::debug!("the crash panel closed before the restart answered");
    }
}

impl Render for CrashPanel {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let motion = Motion::of(cx);
        let sheet = rising(self.sheet(window, cx), motion);
        let theme = Theme::of(window, cx);
        let dim = div()
            .id("daemon-crash-dim")
            .debug_selector(|| "daemon-crash-dim".into())
            .absolute()
            .inset_0()
            .flex()
            .items_center()
            .justify_center()
            .bg(rgba(DIM))
            .text_color(theme.palette(Surface::Window).foreground())
            .font_family(theme.ui_family())
            .occlude()
            .child(sheet)
            .child(ui::window_drag_strip(TITLEBAR_HEIGHT));
        fading(dim, motion)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, Entity, TestAppContext, VisualTestContext};
    use ui::Motion;

    use super::*;
    use crate::system::test_support::link_without_daemon;

    #[gpui::test]
    fn copying_the_diagnostics_puts_the_report_on_the_clipboard_and_says_so(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        let link = Rc::new(link_without_daemon());
        let panel = cx.new(|_| CrashPanel::new("The backend exited 4 times.".into(), link));
        let (heard, said) = async_channel::unbounded();
        let hear = move |_, toast: &ToastContent, _: &mut App| {
            heard.try_send(toast.clone()).unwrap();
        };
        cx.update(|cx| cx.subscribe(&panel, hear).detach());
        panel.update(cx, CrashPanel::copy_report);
        let copied = cx.read_from_clipboard().and_then(|item| item.text());
        assert_eq!(copied.as_deref(), Some("The backend exited 4 times."));
        assert_eq!(
            said.try_recv(),
            Ok(ToastContent::new(ToastKind::Success, COPIED))
        );
    }

    struct Host(Entity<CrashPanel>);

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let layer = div().absolute().inset_0().child(self.0.clone());
            div().relative().size_full().child(layer)
        }
    }

    fn drawn(
        cx: &mut TestAppContext,
        motion: Motion,
    ) -> &mut VisualTestContext {
        cx.update(|cx| {
            ui::init(cx).unwrap();
            cx.set_global(motion);
        });
        let link = Rc::new(link_without_daemon());
        let (_, window) = cx.add_window_view(move |_, cx| {
            Host(cx.new(|_| CrashPanel::new("The backend exited 4 times.".into(), link)))
        });
        window.run_until_parked();
        window
    }

    #[gpui::test]
    fn the_sheet_is_560_wide_over_a_dim_that_fills_the_window(cx: &mut TestAppContext) {
        let window = drawn(cx, Motion::default());
        let viewport = window.update(|window, _| window.viewport_size());
        let sheet = window.debug_bounds("daemon-crash-panel").expect("sheet");
        let dim = window.debug_bounds("daemon-crash-dim").expect("dim");
        assert_eq!(sheet.size.width, px(560.0));
        assert_eq!(dim.size, viewport);
        assert_eq!(sheet.center().x, dim.center().x, "centred");
    }

    #[gpui::test]
    fn under_reduced_motion_the_sheet_starts_in_place(cx: &mut TestAppContext) {
        let window = drawn(cx, Motion::reduced());
        let sheet = window.debug_bounds("daemon-crash-panel").expect("sheet");
        let dim = window.debug_bounds("daemon-crash-dim").expect("dim");
        let off = f32::from(sheet.center().y - dim.center().y);
        assert!(off.abs() <= 0.5, "{off}");
    }
}
