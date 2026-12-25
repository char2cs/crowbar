use editorview::{Access, Document, DocumentOpening, Opening, SaveMark};
use gpui::{App, Entity};
use protocol::PaneId;

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::editor_panes::editor_target::EditorTarget;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::{Requests, send};

#[derive(Debug, Default)]
pub(crate) struct Landed {
    pub(crate) disk: Option<String>,
    pub(crate) version: Option<String>,
    pub(crate) draft: Option<editor::Draft>,
    pub(crate) sealed: bool,
}

impl Landed {
    pub(crate) fn opening(
        &self,
        target: &EditorTarget,
        access: Access,
    ) -> (DocumentOpening, Opening) {
        let (text, saved) = match &self.draft {
            Some(draft) => (draft.text.clone(), Some(draft.saved_text.clone())),
            None => (self.disk.clone().unwrap_or_default(), None),
        };
        let document = DocumentOpening {
            text,
            path: target.label.clone(),
            saved,
        };
        let opening = Opening {
            line: target.line,
            access,
        };
        (document, opening)
    }

    pub(crate) fn name_version(
        &self,
        document: &Entity<Document>,
        cx: &mut App,
    ) {
        let kept = self.draft.as_ref().and_then(|d| d.version.as_deref());
        let read = self.disk.as_deref().zip(self.version.as_deref());
        document.update(cx, |document, _| {
            read.map(|(disk, version)| document.note_version((disk, Some(version))));
            document.keep_version(kept);
        });
    }

    pub(crate) fn text(&self) -> Option<String> {
        let draft = self.draft.as_ref().map(|draft| draft.text.clone());
        draft.or_else(|| self.disk.clone())
    }

    pub(crate) fn tell_dirty(
        &self,
        (pane, requests): (&PaneId, &Requests),
    ) {
        if self.draft.is_none() {
            return;
        }
        let dirty = DocumentRequest::Dirty {
            pane: pane.clone(),
            dirty: true,
        };
        send(requests, ShellRequest::Document(dirty));
    }

    pub(super) fn draft_over_moved_disk(&self) -> bool {
        let (Some(draft), Some(disk)) = (&self.draft, &self.disk) else {
            return false;
        };
        draft.saved_text != *disk && draft.text != *disk
    }

    pub(crate) fn restored(
        &self,
        since: SaveMark,
        (pane, requests): (&PaneId, &Requests),
    ) {
        let (Some(draft), Some(disk)) = (&self.draft, &self.disk) else {
            return;
        };
        if draft.saved_text == *disk {
            return;
        }
        let (pane, text) = (pane.clone(), disk.clone());
        let version = self.version.clone();
        let text = store::DocumentText { text, version };
        let read = DocumentRequest::DiskRead { pane, text, since };
        send(requests, ShellRequest::Document(read));
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use super::*;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        Opened, PANE, PATH, TEXT, opened, shown_text, typed_and_kept,
    };
    use crate::system::test_support::FakeDocuments;

    fn heard_all(heard: &async_channel::Receiver<ShellRequest>) -> Vec<ShellRequest> {
        std::iter::from_fn(|| heard.try_recv().ok()).collect()
    }

    #[gpui::test]
    fn a_dirty_file_comes_back_dirty_after_a_restart_and_says_if_disk_moved(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let pane = PaneId::new(PANE).unwrap();
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        documents.holding(PATH, "moved\n");
        let Opened {
            heard,
            view,
            window,
            ..
        } = opened(&documents, cx);
        let typed = format!("x{TEXT}");
        assert_eq!(window.read(|cx| shown_text(view.read(cx), cx)), typed);
        assert!(
            window.read(|cx| view.read(cx).document().read(cx).is_dirty(cx)),
            "restored dirty"
        );
        let since = window.read(|cx| view.read(cx).document().read(cx).save_mark());
        let moved = store::DocumentText {
            text: "moved\n".to_owned(),
            version: Some(FakeDocuments::version_of("moved\n")),
        };
        let told = [
            ShellRequest::Document(DocumentRequest::Dirty {
                pane: pane.clone(),
                dirty: true,
            }),
            ShellRequest::Document(DocumentRequest::DiskRead {
                pane,
                text: moved,
                since,
            }),
        ];
        assert_eq!(heard_all(&heard), told);
    }

    #[gpui::test]
    fn a_restored_dirty_file_says_so_before_its_tab_is_first_drawn(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        let (panes, heard) =
            crate::panes::surface::editor::document::editor_panes::tests::panes_over(&documents);
        panes.follow(
            &crate::panes::surface::editor::document::editor_panes::tests::layout_with(
                serde_json::json!({"path": PATH}),
            ),
            None,
        );
        crate::panes::surface::editor::document::editor_panes::tests::landed(&panes, &heard);
        let dirty = ShellRequest::Document(DocumentRequest::Dirty {
            pane: PaneId::new(PANE).unwrap(),
            dirty: true,
        });
        assert_eq!(heard_all(&heard), [dirty]);
    }

    #[gpui::test]
    fn a_restored_draft_keeps_the_version_it_was_typed_over(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        drop(typed_and_kept(&documents, cx));
        documents.refusing(PATH, 404);
        let Opened { view, window, .. } = opened(&documents, cx);
        let base = window.read(|cx| {
            let document = view.read(cx).document().read(cx);
            document.base_version().map(str::to_owned)
        });
        assert_eq!(base, Some(FakeDocuments::version_of(TEXT)));
    }
}
