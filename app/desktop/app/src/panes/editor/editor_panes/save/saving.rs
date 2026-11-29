use gpui::{App, Window};
use protocol::PaneId;

use crate::panes::editor::document_source::{save_failed, saved_into};
use crate::panes::editor::editor_panes::EditorPanes;
use crate::shell::inbox::request_queue::send;

const NOTHING_TO_WRITE: &str = "this pane holds nothing to save";

impl EditorPanes {
    pub(crate) fn save(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        self.build_unseen(pane, window, cx);
        self.write(pane, cx);
    }

    fn build_unseen(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        self.join(pane, window, cx);
        let mut panes = self.panes.borrow_mut();
        let unseen = panes.get_mut(pane).filter(|f| f.phase.holds_draft());
        if let Some(followed) = unseen {
            followed.materialize((pane, &self.requests), window, cx);
        }
    }

    fn write(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        let mut panes = self.panes.borrow_mut();
        let writable = panes.get_mut(pane).and_then(|followed| {
            let text = followed.view()?.read(cx).text(cx);
            let file = followed.target.file.clone()?;
            Some((followed, file, text))
        });
        let Some((followed, file, text)) = writable else {
            return send(&self.requests, save_failed(pane.clone(), &NOTHING_TO_WRITE));
        };
        followed.writes.started();
        let done = saved_into(self.requests.clone(), pane.clone(), text.clone());
        let target = (followed.target.chat.as_str(), &file);
        if let Err(error) = self.documents.write(target, &text, done) {
            send(&self.requests, save_failed(pane.clone(), &error));
        }
    }

    pub(crate) fn write_ended(
        &self,
        pane: &PaneId,
    ) {
        if let Some(followed) = self.panes.borrow_mut().get_mut(pane) {
            followed.writes.ended();
        }
    }

    pub(crate) fn is_writing(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.panes
            .borrow()
            .get(pane)
            .is_some_and(|followed| followed.writes.any())
    }

    pub(crate) fn saved(
        &self,
        pane: &PaneId,
        text: &str,
        cx: &mut App,
    ) {
        if let Some(document) = self.document_of(pane, cx) {
            document.update(cx, |document, cx| document.mark_saved(text, cx));
        }
    }

    pub(crate) fn autosave(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        if self.is_dirty(pane, cx) && self.untitled_chat(pane).is_none() {
            self.write(pane, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Focusable as _, TestAppContext};
    use serde_json::json;

    use super::*;
    use crate::panes::editor::document_request::DocumentRequest;
    use crate::panes::editor::editor_panes::Landing;
    use crate::panes::editor::editor_panes::tests::{
        PANE, PATH, TEXT, landed, layout_with, panes_over, shown_in,
    };
    use crate::shell::inbox::shell_request::ShellRequest;
    use crate::test_support::FakeDocuments;

    #[gpui::test]
    fn a_save_writes_the_shown_text_and_tells_the_shell_it_reached_the_file(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), "");
        assert_eq!(landed(&panes, &heard), Landing::Shown);
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.content(&pane, window, cx));
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes(), [(PATH.to_owned(), TEXT.to_owned())]);
        let saved = ShellRequest::Document(DocumentRequest::Saved {
            pane,
            text: TEXT.to_owned(),
        });
        assert_eq!(heard.try_recv().unwrap(), saved);
    }

    #[gpui::test]
    fn an_autosave_writes_only_a_dirty_file(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let cases = [
            (
                json!({"path": PATH}),
                "x",
                vec![(PATH.to_owned(), format!("x{TEXT}"))],
            ),
            (json!({"path": PATH}), "", vec![]),
            (json!({"untitled": true}), "x", vec![]),
        ];
        for (state, typed, expected) in cases {
            let documents = Rc::new(FakeDocuments::default());
            documents.loading("c1");
            documents.holding(PATH, TEXT);
            let (panes, heard) = panes_over(&documents);
            panes.follow(&layout_with(state.clone()), "");
            landed(&panes, &heard);
            let (view, window) = shown_in(&panes, cx);
            window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
            window.simulate_input(typed);
            let pane = PaneId::new(PANE).unwrap();
            window.update(|_, cx| panes.autosave(&pane, cx));
            assert_eq!(documents.writes(), expected, "{state}, typed {typed:?}");
        }
    }

    fn failed_saves(heard: &async_channel::Receiver<ShellRequest>) -> usize {
        let failed = |request: &ShellRequest| {
            matches!(
                request,
                ShellRequest::Document(DocumentRequest::SaveFailed { .. })
            )
        };
        std::iter::from_fn(|| heard.try_recv().ok())
            .filter(failed)
            .count()
    }

    fn saves_failed(
        (panes, heard): (&EditorPanes, &async_channel::Receiver<ShellRequest>),
        pane: &PaneId,
        cx: &mut TestAppContext,
    ) -> [usize; 2] {
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        window.update(|window, cx| panes.save(pane, window, cx));
        let saved = failed_saves(heard);
        let path = protocol::DocumentPath::new(PATH).unwrap();
        window.update(|_, cx| panes.save_as(pane, &path, cx));
        [saved, failed_saves(heard)]
    }

    #[gpui::test]
    fn a_save_with_nothing_to_write_says_it_failed(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let cases = [
            ("a pane not followed", "gone", json!({"path": PATH})),
            ("a file still being read", PANE, json!({"path": PATH})),
            (
                "an untitled pane never drawn",
                PANE,
                json!({"untitled": true}),
            ),
        ];
        for (name, asked, state) in cases {
            let documents = Rc::new(FakeDocuments::default());
            let (panes, heard) = panes_over(&documents);
            panes.follow(&layout_with(state), "");
            let pane = PaneId::new(asked).unwrap();
            assert_eq!(saves_failed((&panes, &heard), &pane, cx), [1, 1], "{name}");
            assert!(documents.writes().is_empty(), "{name}");
        }
    }
}
