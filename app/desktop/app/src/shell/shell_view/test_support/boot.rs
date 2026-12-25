use daemonapi::FakeDaemon;
use gpui::TestAppContext;
use protocol::PaneId;
use std::rc::Rc;
use std::sync::Arc;
use store::extensions::HostExtensionSet;

use crate::panes::surface::kinds::core::core_panes::TERMINAL;
use crate::shell::shell_view::test_support::opened::Opened;
use crate::shell::shell_view::test_support::pane::panes_of;
use crate::shell::shell_view::test_support::rig::{shell_rig, window_over};

pub(crate) fn start(opened: &mut Opened) {
    ready(opened);
    opened.shell.update_in(&mut opened.window, |shell, _, cx| {
        shell.data.lose_projects_snapshot();
        shell.data.lose_projects_snapshot();
        shell.update_landing(cx);
    });
    opened.window.run_until_parked();
}

pub(crate) fn ready(opened: &mut Opened) {
    let gate = opened
        .shell
        .read_with(&opened.window, |shell, _| shell.startup.clone());
    for input in [startup::Input::Restarted, startup::Input::Ready] {
        gate.update(&mut opened.window, |gate, cx| gate.apply(input, cx));
    }
    opened.window.run_until_parked();
}

pub(crate) fn open_shell_to(
    cx: &mut TestAppContext,
    daemon: &Arc<FakeDaemon>,
) -> (Opened, Arc<HostExtensionSet>) {
    let mut rig = shell_rig(cx);
    let extensions = rig.follow_daemon(daemon);
    (placed(settled(window_over(rig, cx))), extensions)
}

pub(crate) fn open_shell_restoring(
    cx: &mut TestAppContext,
    saved: &str,
) -> Opened {
    let mut rig = shell_rig(cx);
    rig.restore(saved);
    settled(window_over(rig, cx))
}

pub(crate) fn open_shell_keeping(
    cx: &mut TestAppContext,
    saved: &str,
    draft: editor::Draft,
) -> Opened {
    let mut rig = shell_rig(cx);
    rig.restore(saved);
    rig.keep(draft);
    placed(settled(window_over(rig, cx)))
}

pub(crate) fn open_shell(cx: &mut TestAppContext) -> Opened {
    let rig = shell_rig(cx);
    settled(window_over(rig, cx))
}

pub(crate) fn open_shell_over(
    cx: &mut TestAppContext,
    documents: &Rc<crate::system::test_support::FakeDocuments>,
) -> Opened {
    let mut rig = shell_rig(cx);
    let documents = Rc::clone(documents);
    let source = move |_: &store::Store| -> crate::panes::surface::editor::document::document_source::SharedSource {
        Rc::<crate::system::test_support::FakeDocuments>::clone(&documents)
    };
    rig.parts.ports.documents = Rc::new(source);
    placed(settled(window_over(rig, cx)))
}

fn settled(mut opened: Opened) -> Opened {
    start(&mut opened);
    opened
        .window
        .executor()
        .advance_clock(crate::shell::shell_view::drive::events::stream::backend::SHOW_DELAY);
    opened.window.run_until_parked();
    opened
}

pub(crate) fn open_shell_unsettled(cx: &mut TestAppContext) -> Opened {
    let rig = shell_rig(cx);
    window_over(rig, cx)
}

pub(crate) fn open_started_shell(cx: &mut TestAppContext) -> Opened {
    placed(open_shell(cx))
}

pub(crate) fn placed(mut opened: Opened) -> Opened {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
        cx.notify();
    });
    opened.window.run_until_parked();
    opened
}

pub(crate) const PLACED: webview::Bounds = webview::Bounds {
    x: 300.0,
    y: 40.0,
    width: 900.0,
    height: 700.0,
};

pub(crate) fn own_keyboard_by_page(opened: &mut Opened) {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.state.apply(Vec::new());
        shell.sync(cx);
    });
    opened.window.update(|window, _| window.activate_window());
    opened.window.run_until_parked();
}

pub(crate) fn with_terminal(cx: &mut TestAppContext) -> (Opened, PaneId) {
    let mut opened = open_shell(cx);
    opened
        .window
        .update(|_, cx| cx.set_global(ui::Motion::reduced()));
    let shell = opened.shell.clone();
    let terminal = shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.new_terminal(window, cx);
        panes_of(shell, TERMINAL).remove(0)
    });
    (opened, terminal)
}
