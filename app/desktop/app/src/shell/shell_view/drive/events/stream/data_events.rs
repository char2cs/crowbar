use std::path::PathBuf;
use std::sync::Arc;

use gpui::{AsyncApp, ClipboardItem, Context, WeakEntity, Window};
use panehost::PageNotice;
use std::sync::atomic::Ordering;
use store::Outcome as DataOutcome;
use ui::ToastKind;

use crate::panes::strip::frozen::page_painted::PagePainted;
use crate::panes::surface::kinds::core::core_panes::{THREAD_ID, chat_type};
use crate::shell::inbox::signal::logged::closed_view;
use crate::shell::ports::file::byte_source::ByteSource;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::events::notice::toasts::notices::show_alert;
use crate::shell::window::notice::notice_key::NoticeKey;

const DESCRIPTOR_CHOICE: ui::FileChoice = ui::FileChoice {
    title: "Select File",
    kind: ui::ChoiceKind::File,
    filter: Some(ui::FileFilter {
        name: None,
        extensions: &["yaml", "yml"],
        mime_types: &["application/yaml", "text/yaml"],
    }),
};

fn first_read(
    paths: &[PathBuf],
    files: &dyn ByteSource,
) -> Option<std::io::Result<Vec<u8>>> {
    paths.first().map(|path| files.read_bytes(path))
}

fn deliver(
    this: &WeakEntity<ShellView>,
    cx: &mut AsyncApp,
    read: Option<std::io::Result<Vec<u8>>>,
) {
    let Some(read) = read else {
        return;
    };
    let delivered = this.update(cx, |this, cx| this.install_descriptor(read, cx));
    closed_view(&delivered, "the descriptor");
}

impl ShellView {
    pub(crate) fn on_data_changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.data_queued.store(false, Ordering::SeqCst);
        if let Some(backend) = &self.settings_backend {
            backend.deliver_pending();
            self.state.set_agents_revision(backend.agents_revision());
        }
        self.sidebar.update(cx, sidebarview::Sidebar::data_changed);
        self.pane_area.pips.data_changed(cx);
        self.backend.workspace.update(cx, |_, cx| cx.notify());
        self.state.set_paired_hosts(&self.data.paired_hosts());
        let departed = self.data.take_departed_chats();
        let left = self.data.take_departed_projects();
        self.close_departed((&departed, &left), cx);
        self.close_withdrawn_extension_tabs(cx);
        self.request_keymap_when_extension_commands_moved();
        self.source.native().data_changed(cx);
        self.follow_loaded_data(cx);
        self.follow_backend(cx);
        self.follow_thread_slots();
        self.state.adopt_unowned();
        self.rearrange_loaded(cx);
        self.show_active_space(cx);
        self.notify_dialogs(cx);
    }

    fn notify_dialogs(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(dialog) = &self.remote_folders {
            dialog.update(cx, |_, cx| cx.notify());
        }
        if let Some(dialog) = &self.folder_import {
            dialog.update(cx, |_, cx| cx.notify());
        }
        if let Some(dialog) = &self.pairing {
            dialog.update(cx, pairing::View::changed);
        }
        if let Some(dialog) = &self.device_offer {
            dialog.update(cx, |_, cx| cx.notify());
        }
    }

    pub(crate) fn on_data_outcome(
        &mut self,
        outcome: DataOutcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            opened @ (DataOutcome::OpenChat { .. }
            | DataOutcome::OpenDraft(_)
            | DataOutcome::ComposeChat(_)) => self.open_told(opened, window, cx),
            DataOutcome::PickDescriptor => self.pick_descriptor(window, cx),
            DataOutcome::PairHost => self.show_pairing(window, cx),
            DataOutcome::AddDevice => self.show_device_offer(cx),
            DataOutcome::ClearBrowsingData => self.clear_browsing_data(cx),
            DataOutcome::CopyText(text) => cx.write_to_clipboard(ClipboardItem::new_string(text)),
            DataOutcome::NameRow { row, name } => self.name_new_row((row, &name), window, cx),
            DataOutcome::Failed(reason) => self.report_failed_command(reason, cx),
            DataOutcome::Noted(text) => self.show_note(text, cx),
            DataOutcome::Refused { title, reason } => self.show_refusal(title, reason, cx),
            DataOutcome::Alert { title, message } => show_alert((title, message), window, cx),
            DataOutcome::FileMoved(moved) => self.file_moved(&moved, cx),
            disk @ (DataOutcome::FileChanged { .. } | DataOutcome::FilesSynced { .. }) => {
                self.disk_changed(disk, cx);
            },
            DataOutcome::RemovalRefused { row, reason } => {
                self.removal_refused(&row, reason, (window, cx));
            },
            DataOutcome::AlsoRemoved { titles } => self.tell_also_removed(&titles, cx),
            followed @ (DataOutcome::OpenIdeTab { .. }
            | DataOutcome::ShowPanel(_)
            | DataOutcome::EnterFolder(_)
            | DataOutcome::RevealFolder(_)
            | DataOutcome::AskedFrom { .. }) => self.run_follow_up(followed, window, cx),
            heard @ (DataOutcome::Attach { .. }
            | DataOutcome::Footer { .. }
            | DataOutcome::ExtensionsChanged(_)
            | DataOutcome::NeedsApproval { .. }
            | DataOutcome::PageAnswered { .. }
            | DataOutcome::ExtensionEvent { .. }) => {
                self.serve_extension_outcome(heard, window, cx);
            },
            DataOutcome::Added(folder) => self.folder_added(&folder, cx),
            DataOutcome::RowKept(row) => self.row_kept(&row, cx),
        }
    }

    pub(super) fn on_page_notice(
        &mut self,
        notice: PageNotice,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.hear_page(notice);
        self.show_frozen(cx);
    }

    pub(crate) fn on_page_painted(
        &mut self,
        painted: &PagePainted,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.page_painted(&painted.pane, painted.ticket);
        self.show_frozen(cx);
    }

    pub(crate) fn show_frozen(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let pages = self.state.frozen_pages();
        let main = self.pane_area.placement.map(|(parent, _)| parent);
        let own = pages.iter().filter(|page| Some(page.window) == main);
        let own: Vec<panehost::FrozenPage> = own.cloned().collect();
        self.pane_area
            .frozen
            .update(cx, |layer, cx| layer.show(own, cx));
        self.show_floating_frozen(&pages, cx);
    }

    fn name_new_row(
        &mut self,
        (row, name): (sidebar::RowId, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.name_new_row((row, name), window, cx);
        });
    }

    pub(crate) fn open_chat(
        &mut self,
        params: crate::error::Result<protocol::Params>,
        born: Option<&str>,
        cx: &mut Context<'_, Self>,
    ) {
        let (Ok(type_id), Ok(params)) = (chat_type(), params) else {
            return;
        };
        self.follow_opened((&type_id, &params), born);
        let chat = params.get(THREAD_ID).map(str::to_owned);
        self.state.open_view(type_id, params);
        self.refresh(cx);
        if let Some(chat) = chat {
            self.reveal_in_sidebar(&chat, cx);
        }
    }

    fn pick_descriptor(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let picked = ui::FileChooser::choose(DESCRIPTOR_CHOICE, window, cx);
        let files = Arc::clone(&self.ports.bytes);
        cx.spawn(async move |this, cx| {
            let read = first_read(&picked.await, files.as_ref());
            deliver(&this, cx, read);
        })
        .detach();
    }

    fn install_descriptor(
        &mut self,
        read: std::io::Result<Vec<u8>>,
        cx: &mut Context<'_, Self>,
    ) {
        match (read, self.settings_backend()) {
            (Ok(text), Some(backend)) => backend.upload_descriptor(text),
            (Err(error), _) => {
                let notice = (
                    ToastKind::Error,
                    format!("The descriptor could not be read: {error}"),
                );
                self.show_notice(NoticeKey::Command, notice, cx);
            },
            (Ok(_), None) => tracing::warn!("the settings are not open; the descriptor is dropped"),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;

    use gpui::TestAppContext;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::chat_params;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, listed, open_started_shell, pictured,
    };
    use crate::system::test_support::MemoryFiles;

    const DESCRIPTOR: &str = "/picked/agent.yaml";

    #[gpui::test]
    fn a_chat_opened_from_elsewhere_unfolds_the_folded_rows_above_it(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_folded_folder((SPACE, "group"));
            shell.data.list_repo_chat((SPACE, "t7"), "group");
            shell.data.sync_projects();
            shell.open_chat(chat_params("t7"), None, cx);
        });
        opened.window.run_until_parked();
        let unfolded = shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).preferences().unfolded
        });
        assert!(unfolded.contains(&"group".to_owned()), "{unfolded:?}");
    }

    fn chosen(paths: Vec<&str>) -> Vec<PathBuf> {
        paths.into_iter().map(PathBuf::from).collect()
    }

    fn covers(call: &webview::Call) -> bool {
        let covered = Some(webview::Visibility::Covered);
        let set = match call {
            webview::Call::SetVisibility { visibility, .. } => Some(*visibility),
            _ => None,
        };
        set == covered
    }

    fn covered(mock: &webview::MockPlatform) -> usize {
        mock.calls().iter().filter(|call| covers(call)).count()
    }

    fn last_visibility(mock: &webview::MockPlatform) -> Option<webview::Visibility> {
        mock.calls().into_iter().rev().find_map(|call| match call {
            webview::Call::SetVisibility { visibility, .. } => Some(visibility),
            _ => None,
        })
    }

    fn frozen(opened: &mut Opened) -> Vec<bool> {
        let pages = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.frozen_pages());
        pages.iter().map(|page| page.settled).collect()
    }

    #[test]
    fn the_first_picked_file_is_read_and_a_cancelled_pick_reads_nothing() {
        let files = MemoryFiles::default();
        files.seed(Path::new(DESCRIPTOR), "name: a");
        let read = first_read(&chosen(vec![DESCRIPTOR]), &files);
        assert_eq!(read.unwrap().unwrap(), b"name: a", "read");
        assert!(first_read(&[], &files).is_none(), "cancelled");
        let missing = first_read(&chosen(vec!["/picked/none.yaml"]), &files);
        assert!(missing.unwrap().is_err(), "unreadable");
    }

    #[gpui::test]
    fn a_prompt_freezes_the_page_under_it_as_a_picture_and_thaws_it_when_it_closes(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let before = covered(&opened.mock);
        let pane = opened.pane.clone();
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.ask_rename((&pane, "Chat"), window, cx);
            });
        opened.window.run_until_parked();
        assert!(
            opened.window.debug_bounds("ui-dialog").is_some(),
            "drawn in the window"
        );
        let shown = Some(webview::Visibility::Shown);
        assert_eq!(last_visibility(&opened.mock), shown, "live until pictured");
        pictured(&mut opened);
        assert_eq!(frozen(&mut opened), [true], "its picture is on screen");
        assert_eq!(
            covered(&opened.mock),
            before + 1,
            "the chat is covered under it"
        );
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert_eq!(opened.window.debug_bounds("ui-dialog"), None, "closed");
        assert_eq!(last_visibility(&opened.mock), shown, "the chat shows again");
        assert_eq!(frozen(&mut opened), [true], "drawn until the page is back");
        let view = opened.mock.live_views()[0];
        opened.mock.finish_reveal(view).unwrap();
        opened.window.run_until_parked();
        assert!(
            frozen(&mut opened).is_empty(),
            "the picture went after the page"
        );
    }
}
