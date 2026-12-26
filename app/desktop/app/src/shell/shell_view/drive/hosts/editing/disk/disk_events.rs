use editorview::DiskTake;
use gpui::Context;
use protocol::PaneId;
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::shell::shell_view::ShellView;

const CHANGED_ON_DISK: &str =
    "Your unsaved changes are kept. Saving will overwrite the on-disk version.";
const CROSSED: &str =
    "This edit replaced one made in another tab. Undo in the source view brings it back.";

impl ShellView {
    pub(crate) fn disk_changed(
        &self,
        outcome: store::Outcome,
        cx: &Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        match outcome {
            store::Outcome::FileChanged { thread, path } => {
                editors.disk_changed((&thread, Some(&path)), cx);
            },
            store::Outcome::FilesSynced { thread } => {
                editors.disk_changed((&thread, None), cx);
            },
            _ => {},
        }
    }

    pub(crate) fn file_moved(
        &mut self,
        moved: &store::FileMove,
        cx: &mut Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        let (commands, kept) = editors.retarget(self.state.layout(), moved, cx);
        for (pane, why) in &kept {
            self.tell_kept(pane, why, cx);
        }
        if commands.is_empty() {
            return;
        }
        self.state.apply(commands);
        self.refresh(cx);
    }

    fn tell_kept(
        &mut self,
        pane: &PaneId,
        why: &'static str,
        cx: &mut Context<'_, Self>,
    ) {
        let name = self.source.native().editors().file_name(pane);
        let Some(name) = name else {
            return;
        };
        let said = ToastContent::new(ToastKind::Error, why).titled(format!("{name} was renamed"));
        self.show_keyed(&format!("kept:{pane}"), (said, ToastLifetime::Auto), cx);
    }

    pub(crate) fn take_disk(
        &mut self,
        read: (&PaneId, (&store::DocumentText, editorview::SaveMark)),
        cx: &mut Context<'_, Self>,
    ) {
        let took = self.source.native().editors().take_disk(read, cx);
        self.disk_taken(read.0, took, cx);
    }

    pub(crate) fn compare_failed(
        &self,
        pane: &PaneId,
    ) {
        self.source.native().editors().compare_failed(pane);
    }

    pub(crate) fn disk_missing(
        &mut self,
        missing: (&PaneId, editor::OpenFailure, editorview::SaveMark),
        cx: &mut Context<'_, Self>,
    ) {
        let pane = missing.0;
        if self.source.native().editors().disk_missing(missing, cx) {
            self.tell_gone(pane, cx);
            self.refresh(cx);
        }
    }

    fn tell_gone(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        let name = editors
            .file_name(pane)
            .filter(|_| editors.is_dirty(pane, cx));
        let Some(name) = name else {
            return;
        };
        let said = ToastContent::new(ToastKind::Error, "Saving will create it again.")
            .titled(format!("{name} is gone from disk"));
        self.show_keyed(&format!("gone:{pane}"), (said, ToastLifetime::Auto), cx);
    }

    pub(crate) fn disk_taken(
        &mut self,
        pane: &PaneId,
        took: DiskTake,
        cx: &mut Context<'_, Self>,
    ) {
        match took {
            DiskTake::Kept => {},
            DiskTake::Taken => {
                self.send_page_text(pane, cx);
                self.send_preview_texts(pane, cx);
            },
            DiskTake::Conflicted => self.tell_taken(pane, ("changed on disk", CHANGED_ON_DISK), cx),
            DiskTake::Crossed => {
                self.send_page_text(pane, cx);
                self.tell_taken(pane, ("was edited in another tab", CROSSED), cx);
            },
        }
    }

    fn tell_taken(
        &mut self,
        pane: &PaneId,
        (what, why): (&str, &'static str),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(name) = self.source.native().editors().file_name(pane) else {
            return;
        };
        let said = ToastContent::new(ToastKind::Warning, why).titled(format!("{name} {what}"));
        self.show_keyed(&format!("disk:{pane}"), (said, ToastLifetime::Auto), cx);
    }
}

#[cfg(test)]
mod tests {
    use editorview::DiskTake;
    use gpui::TestAppContext;

    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_state::seat::Seat;
    use crate::shell::shell_view::test_support::{Opened, PLACED, open_shell, open_started_shell};

    const PATH: &str = "src/pricing.ts";

    fn said_after(
        took: DiskTake,
        cx: &mut TestAppContext,
    ) -> usize {
        let mut opened = open_shell(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_workspace_file((Seat::Main, PATH), cx);
            let pane = shell
                .state
                .showing()
                .and_then(layout::Tab::focused)
                .cloned();
            let pane = pane.expect("the file pane has focus");
            let before = shell.notices.read(cx).len();
            shell.disk_taken(&pane, took, cx);
            shell.notices.read(cx).len() - before
        })
    }

    #[gpui::test]
    fn only_edits_that_replace_words_the_person_has_not_seen_say_so(cx: &mut TestAppContext) {
        let cases = [
            (DiskTake::Taken, 0),
            (DiskTake::Kept, 0),
            (DiskTake::Conflicted, 1),
            (DiskTake::Crossed, 1),
        ];
        for (took, said) in cases {
            assert_eq!(said_after(took, cx), said, "{took:?}");
        }
    }
    fn pages_heard(
        opened: &Opened,
        words: &str,
    ) -> usize {
        let calls = opened.mock.calls();
        let carried = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains(words));
        calls.iter().filter(carried).count()
    }

    fn clean_readme(opened: &mut Opened) -> protocol::PaneId {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            let chat = "t1";
            let spec = PaneSpec::editor(chat, "README.md").expect("a file spec");
            shell.open_spec(Ok(spec), cx);
            let focused = shell.state.showing().and_then(layout::Tab::focused);
            let pane = focused.cloned().expect("the file pane has focus");
            let read = store::DocumentText::from("old words".to_owned());
            shell.land_document((&pane, Ok(read)), cx);
            pane
        })
    }

    #[derive(Debug, Clone, Copy)]
    enum Arrival {
        FromTheWatch,
        FromReload,
    }

    fn arrive(
        opened: &mut Opened,
        (pane, arrival): (&protocol::PaneId, Arrival),
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let editors = shell.source.native().editors();
            assert!(!editors.prepare(pane, window, cx), "the page stays rich");
            let document = editors.document_of(pane, cx).expect("a document");
            let since = document.read(cx).save_mark();
            let disk = store::DocumentText::from("new words".to_owned());
            match arrival {
                Arrival::FromTheWatch => shell.take_disk((pane, (&disk, since)), cx),
                Arrival::FromReload => shell.take_reloaded((pane, (&disk, since)), cx),
            }
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_clean_markdown_page_is_sent_the_text_the_disk_now_holds(cx: &mut TestAppContext) {
        for arrival in [Arrival::FromTheWatch, Arrival::FromReload] {
            let mut opened = open_started_shell(cx);
            let pane = clean_readme(&mut opened);
            opened.window.run_until_parked();
            arrive(&mut opened, (&pane, arrival));
            assert_eq!(pages_heard(&opened, "new words"), 1, "{arrival:?}");
        }
    }
    #[gpui::test]
    fn typing_in_a_page_that_missed_the_disk_text_says_the_file_changed(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = clean_readme(&mut opened);
        opened.window.run_until_parked();
        arrive(&mut opened, (&pane, Arrival::FromTheWatch));
        let shell = opened.shell.clone();
        let (said, kept) = shell.update_in(&mut opened.window, |shell, window, cx| {
            let before = shell.notices.read(cx).len();
            let typed = ("old words typed".to_owned(), 0);
            shell.take_page_text((&pane, &typed), window, cx);
            let editors = shell.source.native().editors();
            let document = editors.document_of(&pane, cx).expect("a document");
            let document = document.read(cx);
            let kept = (document.text(cx), document.has_disk_conflict());
            (shell.notices.read(cx).len() - before, kept)
        });
        assert_eq!(kept, ("old words typed".to_owned(), true));
        assert_eq!(said, 1);
    }

    fn notices_while_typing(
        opened: &mut Opened,
        pane: &protocol::PaneId,
        typed: &(String, u64),
    ) -> usize {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let before = shell.notices.read(cx).len();
            shell.take_page_text((pane, typed), window, cx);
            shell.notices.read(cx).len() - before
        })
    }

    fn edited_in_another_tab(
        opened: &mut Opened,
        pane: &protocol::PaneId,
    ) -> gpui::Entity<editorview::Document> {
        let theirs = editorview::PageEdit {
            page: "another",
            text: "their words",
            revision: 0,
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let editors = shell.source.native().editors();
            editors.prepare(pane, window, cx);
            let document = editors.document_of(pane, cx).expect("a document");
            document.update(cx, |document, cx| document.take_page_edit(theirs, cx));
            document
        })
    }

    #[gpui::test]
    fn typing_over_another_tab_s_edit_says_so_once(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = clean_readme(&mut opened);
        opened.window.run_until_parked();
        let document = edited_in_another_tab(&mut opened, &pane);
        let first = notices_while_typing(&mut opened, &pane, &("my words".to_owned(), 0));
        let told = opened.window.read(|cx| document.read(cx).revision(cx));
        let on = notices_while_typing(&mut opened, &pane, &("my words here".to_owned(), told));
        opened.window.run_until_parked();
        assert_eq!((first, on), (1, 0));
        assert_eq!(pages_heard(&opened, "my words"), 1, "what it now edits");
    }
}
