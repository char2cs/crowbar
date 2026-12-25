use gpui::{App, Window};
use protocol::PaneId;
use store::DocumentText;

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::document_source::save_failed;
use crate::panes::surface::editor::document::editor_panes::EditorPanes;
use crate::panes::surface::editor::document::editor_panes::save::draft::orphaned::not_compared;
use crate::panes::surface::editor::document::editor_panes::save::write::pending_writes::PendingWrites;
use crate::panes::surface::editor::document::save_answers::saved_into;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

const NOTHING_TO_WRITE: &str = "this pane holds nothing to save";
const LOCKED_TITLE: &str = "Workspace is read-only";
const LOCKED_REASON: &str = "Create or switch to a child workspace to edit files.";
const SEALED_TITLE: &str = "File not saved";

impl EditorPanes {
    pub(super) fn waiting_on(
        &self,
        writer: &PaneId,
    ) -> Vec<PaneId> {
        let ended = self.writes.borrow_mut().remove(writer);
        let mut waiting = ended.map_or_default(PendingWrites::into_waiting);
        waiting.retain(|pane| self.contains(pane));
        waiting
    }

    pub(crate) fn save(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        let unwarned = self.moved_unseen(pane);
        self.build_unseen(pane, window, cx);
        if unwarned {
            return send(&self.requests, ShellRequest::SaveAbandoned(pane.clone()));
        }
        if self.is_gone(pane) {
            let ask = DocumentRequest::SaveGone { pane: pane.clone() };
            return send(&self.requests, ShellRequest::Document(ask));
        }
        self.write(pane, cx);
    }

    fn moved_unseen(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        let followed = panes.get(pane);
        followed.is_some_and(|followed| followed.phase.holds_moved_draft())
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

    pub(in crate::panes::surface::editor::document::editor_panes::save) fn write(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        if self.refused(pane, cx) {
            return;
        }
        if self.waits_for_a_write(pane, cx) {
            return;
        }
        if self.waits_for_compare(pane, cx) {
            send(&self.requests, not_compared());
            return send(&self.requests, ShellRequest::SaveAbandoned(pane.clone()));
        }
        let panes = self.panes.borrow();
        let writable = panes.get(pane).and_then(|followed| {
            let text = followed.view()?.read(cx).text(cx);
            let file = followed.target.file.clone()?;
            Some((followed, file, text))
        });
        let Some((followed, file, text)) = writable else {
            return send(&self.requests, save_failed(pane.clone(), &NOTHING_TO_WRITE));
        };
        let started = PendingWrites::new(followed.document(cx).as_ref(), &text);
        self.writes.borrow_mut().insert(pane.clone(), started);
        let done = saved_into(self.requests.clone(), pane.clone(), text.clone());
        let target = (followed.target.chat.as_str(), &file);
        let document = followed.document(cx);
        let base = document.and_then(|held| held.read(cx).base_version().map(str::to_owned));
        if let Err(error) = self.documents.write(target, (&text, base.as_deref()), done) {
            send(&self.requests, save_failed(pane.clone(), &error));
        }
    }

    pub(super) fn refused(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> bool {
        let Some(said) = self.refusal(pane, cx) else {
            return false;
        };
        send(&self.requests, ShellRequest::Outcome(said));
        send(&self.requests, ShellRequest::SaveAbandoned(pane.clone()));
        true
    }

    fn refusal(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> Option<store::Outcome> {
        let panes = self.panes.borrow();
        let followed = panes.get(pane)?;
        if (self.chats.locks)(&followed.target.chat).is_some() {
            return Some(refused_with(LOCKED_TITLE, LOCKED_REASON));
        }
        let reason = followed.document(cx)?.read(cx).notice()?;
        Some(refused_with(SEALED_TITLE, reason))
    }

    pub(crate) fn write_ended(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        let mut waiting = self.waiting_on(pane).into_iter();
        let Some(writer) = waiting.find(|next| self.takes_over(next, cx)) else {
            return;
        };
        let rest: Vec<PaneId> = waiting.collect();
        if let Some(write) = self.writes.borrow_mut().get_mut(&writer) {
            write.wait_all(&rest);
        }
    }

    fn takes_over(
        &self,
        next: &PaneId,
        cx: &App,
    ) -> bool {
        if !self.is_dirty(next, cx) {
            return false;
        }
        self.write(next, cx);
        self.writes.borrow().contains_key(next)
    }

    pub(crate) fn saved(
        &self,
        pane: &PaneId,
        written: &DocumentText,
        cx: &mut App,
    ) {
        let text = &written.text;
        let writes = self.writes.borrow();
        let Some(ours) = writes.get(pane).filter(|write| write.holds(text)) else {
            return;
        };
        let shown = ours.document();
        drop(writes);
        if let Some(document) = shown {
            let saved = (text.as_str(), written.version.as_deref());
            document.update(cx, |document, cx| document.mark_saved_at(saved, cx));
        }
        self.found(pane);
    }

    pub(crate) fn autosave(
        &self,
        pane: &PaneId,
        cx: &App,
    ) {
        if self.is_dirty(pane, cx) && self.untitled_chat(pane).is_none() {
            self.read_before_writing(pane, cx);
        }
    }
}

fn refused_with(
    title: &str,
    reason: &str,
) -> store::Outcome {
    store::Outcome::Refused {
        title: title.to_owned(),
        reason: reason.to_owned(),
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Focusable as _, TestAppContext};
    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::editor_panes::Landing;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PANE, PATH, TEXT, landed, layout_with, panes_locked, panes_over, shown_in, two_panes_on,
        with_pane,
    };
    use crate::system::test_support::FakeDocuments;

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
        panes.follow(&layout_with(json!({"path": PATH})), None);
        assert_eq!(landed(&panes, &heard), Landing::Shown);
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        let pane = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.content(&pane, window, cx));
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes(), [(PATH.to_owned(), TEXT.to_owned())]);
        let text = DocumentText {
            text: TEXT.to_owned(),
            version: Some(FakeDocuments::version_of(TEXT)),
        };
        let saved = ShellRequest::Document(DocumentRequest::Saved { pane, text });
        assert_eq!(heard.try_recv().unwrap(), saved);
    }

    #[gpui::test]
    fn an_answer_to_a_write_made_before_a_rename_leaves_the_new_tab_unsaved(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        documents.holding("b.ts", TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("x");
        documents.hold_writes();
        let pane = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.save(&pane, window, cx));
        let sent = format!("x{TEXT}");
        window.update(|_, cx| panes.keep_draft(&pane, cx));
        panes.follow(&layout_with(json!({"path": "b.ts"})), None);
        panes.land(&pane, Ok(TEXT.into()));
        window.update(|window, cx| {
            panes.content(&pane, window, cx);
            panes.document_of(&pane, cx).expect("the new tab");
        });
        window.update(|_, cx| {
            let document = panes.document_of(&pane, cx).expect("the new tab");
            document.update(cx, |document, cx| document.mark_saved("older", cx));
            panes.saved(&pane, &sent.as_str().into(), cx);
            assert_eq!(document.read(cx).saved_text(), "older", "not its write");
        });
    }

    fn typed_over_held_writes<'a>(
        documents: &Rc<FakeDocuments>,
        cx: &'a mut TestAppContext,
    ) -> (
        Rc<EditorPanes>,
        async_channel::Receiver<ShellRequest>,
        &'a mut gpui::VisualTestContext,
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("x");
        while heard.try_recv().is_ok() {}
        (panes, heard, window)
    }

    #[gpui::test]
    fn a_second_save_waits_and_names_the_version_the_first_answered(cx: &mut TestAppContext) {
        let documents = Rc::new(FakeDocuments::default());
        documents.hold_writes();
        let (panes, heard, window) = typed_over_held_writes(&documents, cx);
        let pane = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.save(&pane, window, cx));
        window.simulate_input("y");
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert_eq!(documents.writes().len(), 1, "one at a time");
        documents.finish_write(Ok(()));
        let answered = std::iter::from_fn(|| heard.try_recv().ok()).find_map(|told| match told {
            ShellRequest::Document(DocumentRequest::Saved { text, .. }) => Some(text),
            _ => None,
        });
        let answered = answered.expect("the first answer");
        window.update(|_, cx| {
            panes.saved(&pane, &answered, cx);
            panes.write_ended(&pane, cx);
        });
        let first = FakeDocuments::version_of(&format!("x{TEXT}"));
        let read = FakeDocuments::version_of(TEXT);
        assert_eq!(documents.bases(), [Some(read), Some(first)]);
        assert_eq!(documents.writes()[1].1, format!("xy{TEXT}"));
    }

    #[gpui::test]
    fn a_save_in_a_second_pane_on_the_file_waits_for_the_first(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.hold_writes();
        documents.loading("c1");
        documents.loading("c2");
        documents.holding(PATH, TEXT);
        let (panes, _heard) = panes_over(&documents);
        panes.follow(&two_panes_on(PATH), None);
        let [first, second] = [PANE, "f2"].map(|pane| PaneId::new(pane).unwrap());
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        panes.land(&first, Ok(TEXT.into()));
        panes.land(&second, Ok(TEXT.into()));
        for pane in [&first, &second] {
            window.update(|window, cx| panes.content(pane, window, cx));
        }
        for pane in [&first, &second] {
            window.update(|window, cx| panes.save(pane, window, cx));
        }
        assert_eq!(documents.writes().len(), 1, "one at a time per file");
    }

    fn two_tabs_one_writing<'a>(
        documents: &Rc<FakeDocuments>,
        cx: &'a mut TestAppContext,
    ) -> (
        Rc<EditorPanes>,
        async_channel::Receiver<ShellRequest>,
        &'a mut gpui::VisualTestContext,
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        documents.hold_writes();
        documents.loading("c1");
        documents.loading("c2");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(documents);
        panes.follow(&two_panes_on(PATH), None);
        let [first, second] = [PANE, "f2"].map(|pane| PaneId::new(pane).unwrap());
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        for pane in [&first, &second] {
            panes.land(pane, Ok(TEXT.into()));
            window.update(|window, cx| panes.content(pane, window, cx));
        }
        let document = window.update(|_, cx| panes.document_of(&first, cx));
        document.expect("shown").update(window, |document, cx| {
            document.take_page_text("typed\n", cx);
        });
        for pane in [&first, &second] {
            window.update(|window, cx| panes.save(pane, window, cx));
        }
        while heard.try_recv().is_ok() {}
        (panes, heard, window)
    }

    #[gpui::test]
    fn a_save_waiting_on_one_that_is_refused_takes_over(cx: &mut TestAppContext) {
        let documents = Rc::new(FakeDocuments::default());
        let (panes, _heard, window) = two_tabs_one_writing(&documents, cx);
        let [first, second] = [PANE, "f2"].map(|pane| PaneId::new(pane).unwrap());
        documents.finish_write(Err(500));
        window.update(|_, cx| panes.write_ended(&first, cx));
        assert!(panes.is_writing(&second) && !panes.is_writing(&first));
    }

    fn type_into(
        (panes, pane): (&EditorPanes, &PaneId),
        text: &str,
        window: &mut gpui::VisualTestContext,
    ) {
        let document = window.update(|_, cx| panes.document_of(pane, cx));
        document.expect("shown").update(window, |document, cx| {
            document.take_page_text(text, cx);
        });
    }

    #[gpui::test]
    fn a_waiter_that_cannot_write_hands_on_to_the_next(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.hold_writes();
        for chat in ["c1", "c2", "c3"] {
            documents.loading(chat);
        }
        documents.holding(PATH, TEXT);
        let locked = Rc::new(std::cell::Cell::new(false));
        let held = Rc::clone(&locked);
        let locks =
            Rc::new(move |chat: &str| (held.get() && chat == "c2").then(|| "locked".into()));
        let (panes, _heard) = panes_locked(&documents, locks);
        let layout = with_pane(two_panes_on(PATH), ("f3", "c3"), json!({"path": PATH}));
        panes.follow(&layout, None);
        let all = [PANE, "f2", "f3"].map(|pane| PaneId::new(pane).unwrap());
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        for pane in &all {
            panes.land(pane, Ok(TEXT.into()));
            window.update(|window, cx| panes.content(pane, window, cx));
        }
        type_into((&panes, &all[0]), "one\n", window);
        for pane in &all {
            window.update(|window, cx| panes.save(pane, window, cx));
        }
        type_into((&panes, &all[0]), "two\n", window);
        locked.set(true);
        window.update(|_, cx| panes.write_ended(&all[0], cx));
        assert!(panes.is_writing(&all[2]), "the third took over");
    }

    #[gpui::test]
    fn a_waiting_save_is_written_when_the_writing_tab_has_closed(cx: &mut TestAppContext) {
        let documents = Rc::new(FakeDocuments::default());
        let (panes, _heard, window) = two_tabs_one_writing(&documents, cx);
        let [first, second] = [PANE, "f2"].map(|pane| PaneId::new(pane).unwrap());
        let document = window.update(|_, cx| panes.document_of(&second, cx));
        document.expect("shared").update(window, |document, cx| {
            document.take_page_text("more\n", cx);
        });
        panes.panes.borrow_mut().remove(&first);
        window.update(|_, cx| panes.write_ended(&first, cx));
        assert_eq!(documents.writes().len(), 2, "the other tab's write");
        documents.finish_write(Ok(()));
        assert!(panes.is_writing(&second), "it is now the writer");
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
            panes.follow(&layout_with(state.clone()), None);
            landed(&panes, &heard);
            let (view, window) = shown_in(&panes, cx);
            window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
            window.simulate_input(typed);
            let pane = PaneId::new(PANE).unwrap();
            window.update(|_, cx| panes.autosave(&pane, cx));
            told_disk(&panes, &heard, window);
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
            panes.follow(&layout_with(state), None);
            let pane = PaneId::new(asked).unwrap();
            assert_eq!(saves_failed((&panes, &heard), &pane, cx), [1, 1], "{name}");
            assert!(documents.writes().is_empty(), "{name}");
        }
    }

    fn told_disk(
        panes: &EditorPanes,
        heard: &async_channel::Receiver<ShellRequest>,
        cx: &mut TestAppContext,
    ) {
        let read =
            std::iter::from_fn(|| heard.try_recv().ok()).filter_map(|request| match request {
                ShellRequest::Document(DocumentRequest::DiskRead { pane, text, since }) => {
                    Some((pane, text, since))
                },
                _ => None,
            });
        for (pane, text, since) in read {
            cx.update(|cx| panes.take_disk((&pane, (&text, since)), cx));
        }
    }

    fn abandoned(heard: &async_channel::Receiver<ShellRequest>) -> Vec<String> {
        std::iter::from_fn(|| heard.try_recv().ok())
            .filter_map(|request| match request {
                ShellRequest::SaveAbandoned(pane) => Some(pane.to_string()),
                _ => None,
            })
            .collect()
    }

    #[gpui::test]
    fn no_pane_saves_a_never_drawn_draft_over_a_file_changed_since_it_was_read(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.loading("c2");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        let draft = editor::Draft {
            uri: editor::workspace_uri("w1", PATH),
            text: "typed".to_owned(),
            saved_text: TEXT.to_owned(),
            detached: false,
            version: None,
        };
        panes.write_draft(draft).unwrap();
        panes.follow(&two_panes_on(PATH), None);
        landed(&panes, &heard);
        landed(&panes, &heard);
        documents.holding(PATH, "moved\n");
        for thread in ["c1", "c2"] {
            cx.update(|cx| panes.disk_changed((thread, Some(PATH)), cx));
        }
        told_disk(&panes, &heard, cx);
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        for pane in [PANE, "f2"] {
            let pane = PaneId::new(pane).unwrap();
            window.update(|window, cx| panes.save(&pane, window, cx));
        }
        assert!(documents.writes().is_empty(), "{:?}", documents.writes());
        assert_eq!(abandoned(&heard), [PANE, "f2"], "each close is given up");
    }

    type Autosaved = (Vec<(String, String)>, String);

    fn autosaved_over(
        disk: &str,
        cx: &mut TestAppContext,
    ) -> Autosaved {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("x");
        documents.holding(PATH, disk);
        let pane = PaneId::new(PANE).unwrap();
        for _ in 0..2 {
            window.update(|_, cx| panes.autosave(&pane, cx));
            told_disk(&panes, &heard, window);
        }
        let shown = view.read_with(window, editorview::EditorView::text);
        (documents.writes(), shown)
    }

    #[gpui::test]
    fn an_autosave_never_writes_over_a_file_changed_on_disk(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let (writes, shown) = autosaved_over("theirs\n", cx);
        assert!(writes.is_empty(), "{writes:?}");
        assert_eq!(shown, format!("x{TEXT}"), "the typed text stays");
    }

    #[gpui::test]
    fn a_save_in_a_locked_workspace_says_so_as_develop_does(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_locked(&documents, Rc::new(|_| Some("locked".to_owned())));
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (_view, window) = shown_in(&panes, cx);
        let pane = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.save(&pane, window, cx));
        assert!(documents.writes().is_empty(), "{:?}", documents.writes());
        let said = store::Outcome::Refused {
            title: "Workspace is read-only".to_owned(),
            reason: "Create or switch to a child workspace to edit files.".to_owned(),
        };
        assert_eq!(heard.try_recv().unwrap(), ShellRequest::Outcome(said));
        assert_eq!(abandoned(&heard), [PANE], "a waiting close is given up");
    }

    #[gpui::test]
    fn an_autosave_that_cannot_read_the_file_says_so_and_writes_nothing(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("x");
        while heard.try_recv().is_ok() {}
        documents.refusing(PATH, 500);
        let pane = PaneId::new(PANE).unwrap();
        window.update(|_, cx| panes.autosave(&pane, cx));
        told_disk_missing(&panes, &heard, window);
        assert!(documents.writes().is_empty(), "{:?}", documents.writes());
        let said = std::iter::from_fn(|| heard.try_recv().ok());
        assert!(
            said.into_iter()
                .any(|request| matches!(request, ShellRequest::Outcome(_)))
        );
    }

    fn told_disk_missing(
        panes: &EditorPanes,
        heard: &async_channel::Receiver<ShellRequest>,
        cx: &mut TestAppContext,
    ) {
        let Ok(ShellRequest::Document(DocumentRequest::DiskMissing {
            pane,
            failure,
            since,
        })) = heard.try_recv()
        else {
            panic!("the failed read reaches the shell");
        };
        cx.update(|cx| panes.disk_missing((&pane, failure, since), cx));
    }
}
