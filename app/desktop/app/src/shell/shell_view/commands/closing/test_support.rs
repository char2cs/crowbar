use protocol::PaneId;

use crate::panes::editor::document_request::DocumentRequest;
use crate::panes::editor::saved_file::SavedFile;
use crate::panes::kinds::pane_spec::PaneSpec;
use crate::shell::dialogs::unsaved::close_choice::CloseChoice;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::tests::Opened;

pub(super) const FILE: &str = "src/a.rs";

pub(super) fn alerts_asked(opened: &Opened) -> usize {
    let asked = |call: &&webview::Call| matches!(call, webview::Call::AskAlert { .. });
    opened.mock.calls().iter().filter(asked).count()
}

pub(super) fn unsaved_file(
    opened: &mut Opened,
    (chat, path): (&str, &str),
) -> PaneId {
    opened.shell.update(&mut opened.window, |shell, cx| {
        let spec = PaneSpec::editor(chat, path).unwrap();
        shell.state.open_spec(spec.clone());
        let file = shell.state.document_pane(&spec).unwrap();
        shell.state.mark_dirty(file.clone());
        shell.refresh(cx);
        file
    })
}

pub(super) fn open(
    opened: &Opened,
    pane: &PaneId,
) -> bool {
    opened.shell.read_with(&opened.window, |shell, _| {
        shell.state.layout().pane(pane).is_some()
    })
}

pub(super) fn answer(
    opened: &mut Opened,
    choice: CloseChoice,
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.choose_closing(choice, window, cx);
    });
}

pub(super) fn focus(
    opened: &mut Opened,
    pane: &PaneId,
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.source.native().focus(pane, window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn untitled_typed(opened: &mut Opened) -> PaneId {
    opened.shell.update(&mut opened.window, ShellView::new_file);
    opened.window.run_until_parked();
    let pane = opened.shell.read_with(&opened.window, |shell, _| {
        shell
            .state
            .showing()
            .and_then(layout::Tab::focused)
            .cloned()
    });
    let pane = pane.expect("the untitled pane has focus");
    focus(opened, &pane);
    opened.window.simulate_input("typed");
    opened.window.run_until_parked();
    pane
}

pub(super) fn close_window(opened: &mut Opened) -> bool {
    let closes = opened
        .shell
        .update(&mut opened.window, ShellView::allow_window_close);
    opened.window.run_until_parked();
    closes
}

pub(super) fn document(
    opened: &mut Opened,
    request: DocumentRequest,
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.on_document(request, window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn saved_as(
    opened: &mut Opened,
    pane: &PaneId,
    text: &str,
) {
    let path = protocol::DocumentPath::new("src/new.rs").unwrap();
    let saved = SavedFile {
        path,
        text: text.to_owned(),
    };
    let pane = pane.clone();
    document(opened, DocumentRequest::SavedAs { pane, saved });
}
