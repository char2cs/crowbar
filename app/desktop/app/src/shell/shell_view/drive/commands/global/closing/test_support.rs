use std::rc::Rc;

use protocol::PaneId;

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::saved_file::SavedFile;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::{Opened, open_shell_over};
use crate::system::test_support::FakeDocuments;

pub(super) const FILE: &str = "src/a.rs";
pub(super) const HOST_FILE: &str = "/etc/a.rs";
const SAVE_BUTTON: usize = 2;

pub(super) fn open_over_files(cx: &mut gpui::TestAppContext) -> (Opened, Rc<FakeDocuments>) {
    let documents = Rc::new(FakeDocuments::default());
    documents.loading("t1");
    documents.holding(HOST_FILE, "saved");
    let opened = open_shell_over(cx, &documents);
    (opened, documents)
}

pub(super) fn host_file() -> PaneSpec {
    let mut spec = PaneSpec::editor("t1", HOST_FILE).unwrap();
    let state = serde_json::json!({"path": HOST_FILE, "absolute": true});
    spec.state = protocol::PaneState::new(state).unwrap();
    spec
}

pub(super) fn typed_host_file(opened: &mut Opened) -> PaneId {
    let pane = opened.shell.update(&mut opened.window, |shell, cx| {
        shell.open_spec(Ok(host_file()), cx);
        let focused = shell.state.showing().and_then(layout::Tab::focused);
        focused.cloned().expect("the file pane has focus")
    });
    opened.window.run_until_parked();
    focus(opened, &pane);
    opened.window.simulate_input("x");
    opened.window.run_until_parked();
    pane
}

fn unsaved_draft() -> editor::Draft {
    editor::Draft {
        uri: editor::host_uri(HOST_FILE),
        text: "typed".to_owned(),
        saved_text: "saved".to_owned(),
        detached: false,
        version: None,
    }
}

pub(super) fn restored_unseen(opened: &mut Opened) -> PaneId {
    let pane = opened.shell.update(&mut opened.window, |shell, cx| {
        let editors = shell.source.native().editors();
        editors.write_draft(unsaved_draft()).unwrap();
        let spec = host_file();
        shell.state.open_spec(spec.clone());
        let file = shell.state.document_pane(&spec).unwrap();
        crate::system::test_support::open_chat(&mut shell.state, "t2");
        shell.refresh(cx);
        file
    });
    opened.window.run_until_parked();
    pane
}

pub(super) fn quit_saving(opened: &mut Opened) {
    opened.mock.press_button(SAVE_BUTTON);
    opened
        .shell
        .update(&mut opened.window, ShellView::request_quit);
    opened.window.run_until_parked();
}

pub(super) fn closing(opened: &Opened) -> bool {
    opened
        .shell
        .read_with(&opened.window, |shell, _| shell.closes.current().is_some())
}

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
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.new_file(crate::shell::shell_state::seat::Seat::Main, cx);
    });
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
        version: None,
    };
    let pane = pane.clone();
    document(opened, DocumentRequest::SavedAs { pane, saved });
}
