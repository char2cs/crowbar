use gpui::{Context, Window};
use protocol::{DisplayText, PaneId};

use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::shell::shell_view::ShellView;

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::editor_panes::{Landing, PaneView};
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

pub(crate) const SAVE_FAILED: &str = "Failed to save file";

impl ShellView {
    pub(crate) fn on_document(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::Read { pane, read } => self.land_read((&pane, read), window, cx),
            DocumentRequest::Retry { pane } => self.retry_document(&pane, cx),
            DocumentRequest::Dirty { pane, dirty: true } => {
                self.state.mark_dirty(pane);
                self.dirty_changed(cx);
            },
            DocumentRequest::Dirty { pane, dirty: false } => self.turned_clean(&pane, cx),
            DocumentRequest::Save { pane } => self.save_document(&pane, window, cx),
            DocumentRequest::SavedAs { pane, saved } => {
                self.adopt_saved_as((&pane, &saved), cx);
            },
            DocumentRequest::SaveGone { pane } => self.ask_to_recreate(&pane, window, cx),
            DocumentRequest::Paused { pane } => self.edits_paused(&pane, cx),
            DocumentRequest::Saved { pane, text } => self.save_landed((&pane, &text), cx),
            DocumentRequest::SaveConflicted { pane } => self.save_conflicted(&pane, cx),
            DocumentRequest::RereadFailed { pane, reason } => self.refuse_save(&pane, reason, cx),
            DocumentRequest::StillGone { pane } => {
                self.source.native().editors().write_new(&pane, cx);
            },
            DocumentRequest::SaveFailed { pane, reason } => self.save_refused(&pane, reason, cx),
            DocumentRequest::CompareFailed { pane } => self.compare_failed(&pane),
            DocumentRequest::DiskRead { pane, text, since } => {
                self.take_disk((&pane, (&text, since)), cx);
            },
            DocumentRequest::Reloaded { pane, text, since } => {
                self.take_reloaded((&pane, (&text, since)), cx);
            },
            DocumentRequest::DiskMissing {
                pane,
                failure,
                since,
            } => self.disk_missing((&pane, failure, since), cx),
            DocumentRequest::PageEdited { pane, text } => {
                self.take_page_text((&pane, &text), window, cx);
            },
            other => self.following_focus(cx, |this, cx| this.on_view_request(other, window, cx)),
        }
    }

    fn on_view_request(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::ShowSource { pane } => {
                self.show_pane_view(&pane, PaneView::Source, cx);
            },
            DocumentRequest::ShowRich { pane } => self.show_pane_view(&pane, PaneView::Rich, cx),
            DocumentRequest::Preview { pane } => self.open_file_preview(&pane, cx),
            DocumentRequest::Definition { pane, path, at } => {
                self.open_definition((&pane, &path, at), window, cx);
            },
            DocumentRequest::DefinitionOutside { path, .. } => self.definition_outside(path, cx),
            DocumentRequest::SaveAsFree { pane, path } => {
                self.write_untitled_as((&pane, &path), window, cx);
            },
            DocumentRequest::SaveAsFailed { pane, reason } => {
                self.say_name_unchecked(&pane, reason, cx);
            },
            DocumentRequest::SaveAsTaken { pane, path } => {
                self.refuse_taken_name((&pane, &path), cx);
            },
            _ => {},
        }
    }

    fn land_read(
        &mut self,
        (pane, read): (&PaneId, Result<store::DocumentText, editor::OpenFailure>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.land_document((pane, read), cx);
        if self.source.native().editors().prepare(pane, window, cx) {
            self.refresh(cx);
        }
        self.send_page_text(pane, cx);
        self.send_preview_texts(pane, cx);
    }

    fn save_landed(
        &self,
        (pane, text): (&PaneId, &store::DocumentText),
        cx: &mut Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        editors.saved(pane, text, cx);
        editors.write_ended(pane, cx);
        if editors.is_writing(pane) {
            return;
        }
        let shown = editors.document_of(pane, cx);
        match shown.map(|document| document.read(cx).is_dirty(cx)) {
            Some(false) => return,
            Some(true) => {},
            None => send(&self.requests, ShellRequest::ResumeClosing),
        }
        self.abandon_save(pane);
    }

    fn save_refused(
        &mut self,
        pane: &PaneId,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        self.source.native().editors().write_ended(pane, cx);
        self.refuse_save(pane, reason, cx);
    }

    fn turned_clean(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.source.native().editors().discard_draft(pane);
        self.source.native().editors().take_up_disk(pane, cx);
        self.state.clear_dirty(pane);
        self.dirty_changed(cx);
        self.send_preview_texts(pane, cx);
    }

    fn edits_paused(
        &mut self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        if !self.source.native().editors().leads(pane, cx) {
            return;
        }
        self.source.native().editors().keep_draft(pane, cx);
        self.send_preview_texts(pane, cx);
        if self.autosaves() {
            self.source.native().editors().autosave(pane, cx);
        }
    }

    pub(crate) fn land_document(
        &mut self,
        (pane, read): (&PaneId, Result<store::DocumentText, editor::OpenFailure>),
        cx: &mut Context<'_, Self>,
    ) {
        match self.source.native().editors().land(pane, read) {
            Landing::Shown => self.state.settle_file_pane(pane),
            Landing::Refused(failure) => return self.refuse_read(pane, &failure, cx),
            Landing::Quiet => {},
        }
        self.refresh(cx);
    }

    fn retry_document(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.source.native().editors().retry(pane);
        for view in self.every_layout() {
            view.update(cx, |_, cx| cx.notify());
        }
    }

    fn dirty_changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        send(&self.requests, ShellRequest::ResumeClosing);
        self.refresh(cx);
    }

    pub(crate) fn refuse_save(
        &mut self,
        pane: &PaneId,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        let said = ToastContent::new(ToastKind::Error, reason).titled(SAVE_FAILED.to_owned());
        self.show_keyed(&format!("save:{pane}"), (said, ToastLifetime::Auto), cx);
        if !self.source.native().editors().is_writing(pane) {
            self.abandon_save(pane);
        }
    }

    fn refuse_read(
        &mut self,
        pane: &PaneId,
        failure: &editor::OpenFailure,
        cx: &mut Context<'_, Self>,
    ) {
        let said = DisplayText::new(failure.title()).and_then(|title| {
            DisplayText::new(failure.message()).map(|message| (Some(title), message))
        });
        match said {
            Ok(said) => self.refuse_open(pane, &said, cx),
            Err(error) => {
                tracing::warn!(%error, %pane, "a refused read has no words to say why");
                self.state.withdraw_open(pane);
                self.refresh(cx);
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::{Opened, PLACED, open_started_shell};

    const PATH: &str = "src/pricing.ts";
    const README: &str = "README.md";

    fn opened_file(opened: &mut Opened) -> PaneId {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_workspace_file((crate::shell::shell_state::seat::Seat::Main, PATH), cx);
            let focused = shell.state.showing().and_then(layout::Tab::focused);
            focused.cloned().expect("the file pane has focus")
        })
    }

    fn toasts(opened: &mut Opened) -> usize {
        opened.window.executor().advance_clock(ui::timing::SLOW);
        opened.window.run_until_parked();
        opened
            .shell
            .update(&mut opened.window, |shell, cx| shell.notices.read(cx).len())
    }

    fn pane_state(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<serde_json::Value> {
        opened.shell.update(&mut opened.window, |shell, _| {
            let instance = shell.state.layout().pane(pane);
            instance.map(|instance| instance.state.as_value().clone())
        })
    }

    fn land(
        opened: &mut Opened,
        pane: &PaneId,
        read: Result<store::DocumentText, editor::OpenFailure>,
    ) {
        let reading = (pane, read);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.land_document(reading, cx);
        });
    }

    #[gpui::test]
    fn a_fresh_file_that_reads_is_kept_and_one_that_cannot_closes_and_says_why(
        cx: &mut TestAppContext
    ) {
        let refused = editor::OpenFailure::of(PATH, 413, None);
        let kept = serde_json::json!({"path": PATH});
        let cases = [(Ok("a".into()), Some(kept), 0), (Err(refused), None, 1)];
        for (read, expected, said) in cases {
            let mut opened = open_started_shell(cx);
            let pane = opened_file(&mut opened);
            let before = toasts(&mut opened);
            land(&mut opened, &pane, read);
            assert_eq!(toasts(&mut opened) - before, said, "toasts");
            assert_eq!(pane_state(&mut opened, &pane), expected);
        }
    }

    fn shows(call: &webview::Call) -> bool {
        let webview::Call::SetVisibility { visibility, .. } = call else {
            return false;
        };
        *visibility == webview::Visibility::Shown
    }

    fn shown_pages(opened: &Opened) -> usize {
        opened
            .mock
            .calls()
            .iter()
            .filter(|call| shows(call))
            .count()
    }

    fn restored_readme(opened: &mut Opened) -> PaneId {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            let chat = shell
                .owner_for(crate::shell::shell_state::seat::Seat::Main, "a file")
                .expect("a chat to read from");
            let mut spec = PaneSpec::editor(&chat, README).expect("a file spec");
            spec.state = protocol::PaneState::new(serde_json::json!({"path": README}))
                .expect("a restored file's state");
            shell.open_spec(Ok(spec), cx);
            let focused = shell.state.showing().and_then(layout::Tab::focused);
            focused.cloned().expect("the file pane has focus")
        })
    }

    #[gpui::test]
    fn a_markdown_file_that_comes_back_on_try_again_shows_its_rich_page(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = restored_readme(&mut opened);
        let gone = editor::OpenFailure::of(README, 404, None);
        land(&mut opened, &pane, Err(gone));
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.retry_document(&pane, cx);
        });
        let before = shown_pages(&opened);
        land(&mut opened, &pane, Ok("# Title\n".into()));
        assert!(shown_pages(&opened) > before, "the rich page is shown");
    }
}
