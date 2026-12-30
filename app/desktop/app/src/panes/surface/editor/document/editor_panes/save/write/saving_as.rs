use editorview::DiskTake;
use gpui::App;
use protocol::{DocumentPath, PaneId};

use crate::panes::surface::editor::document::document_source::save_failed;
use crate::panes::surface::editor::document::editor_panes::load::follow::arrival::Arrival;
use crate::panes::surface::editor::document::editor_panes::view::show::view_events::listen;
use crate::panes::surface::editor::document::editor_panes::{Adoption, EditorPanes, SaveAsPanes};
use crate::panes::surface::editor::document::save_answers::{
    checked_into, name_unchecked, saved_as_into,
};
use crate::panes::surface::editor::document::saved_file::SavedFile;
use crate::shell::inbox::signal::request_queue::send;

impl EditorPanes {
    pub(crate) fn untitled_chat(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let panes = self.panes.borrow();
        let followed = panes.get(pane)?;
        let untitled = followed.target.file.is_none();
        untitled.then(|| followed.target.owner.clone())
    }

    pub(crate) fn check_name(
        &self,
        pane: &PaneId,
        path: &DocumentPath,
    ) {
        let panes = self.panes.borrow();
        let Some(followed) = panes.get(pane) else {
            return;
        };
        let done = checked_into(self.requests.clone(), pane.clone(), path.clone());
        if let Err(error) = self.documents.read(&followed.target.owner, path, done) {
            send(&self.requests, name_unchecked(pane.clone(), &error));
        }
    }

    pub(crate) fn save_as(
        &self,
        pane: &PaneId,
        path: &DocumentPath,
        cx: &App,
    ) {
        if self.refused(pane, cx) {
            return;
        }
        let panes = self.panes.borrow();
        let shown = panes
            .get(pane)
            .and_then(|followed| Some((followed, followed.document(cx)?.read(cx).text(cx))));
        let Some((followed, text)) = shown else {
            let nothing = "this pane holds nothing to save";
            return send(&self.requests, save_failed(pane.clone(), &nothing));
        };
        let saved = SavedFile {
            path: path.clone(),
            text: text.clone(),
            version: None,
        };
        let done = saved_as_into(self.requests.clone(), pane.clone(), saved);
        if let Err(error) =
            self.documents
                .write((&followed.target.owner, path), (&text, None), done)
        {
            send(&self.requests, save_failed(pane.clone(), &error));
        }
    }

    pub(crate) fn rebind(
        &self,
        (untitled, file_pane): (&PaneId, PaneId),
        saved: &SavedFile,
        cx: &mut App,
    ) {
        let Some(mut followed) = self.panes.borrow_mut().remove(untitled) else {
            return;
        };
        followed.target.file = Some(saved.path.clone());
        saved.path.as_str().clone_into(&mut followed.target.label);
        followed.target.arrival = Arrival::Restored;
        followed.key = self.key_of(&followed.target);
        followed.told = followed
            .view()
            .map(|view| listen(view, (&file_pane, &self.requests), cx));
        if let Some(document) = followed.document(cx) {
            document.update(cx, |document, cx| document.rebind(saved.path.as_str(), cx));
            let written = (saved.text.as_str(), saved.version.as_deref());
            document.update(cx, |document, cx| document.mark_saved_at(written, cx));
        }
        self.panes.borrow_mut().insert(file_pane, followed);
    }

    pub(crate) fn adopt(
        &self,
        (panes, saved): (SaveAsPanes<'_>, &SavedFile),
        cx: &mut App,
    ) -> Adoption {
        let SaveAsPanes { holder, untitled } = panes;
        let late = self
            .document_of(untitled, cx)
            .map(|document| document.read(cx).text(cx))
            .filter(|typed| *typed != saved.text);
        let Some(document) = self.document_of(holder, cx) else {
            return Adoption::Replaces(DiskTake::Kept);
        };
        let held = document.read(cx);
        let edited = held.is_dirty(cx) && held.text(cx) != saved.text;
        let took = document.update(cx, |document, cx| {
            let since = document.save_mark();
            document.take_disk_text((&saved.text, since), cx)
        });
        match (late, edited) {
            (Some(_), true) => Adoption::Stays(took),
            (Some(late), false) => {
                document.update(cx, |document, cx| document.take_page_text(&late, cx));
                Adoption::Replaces(DiskTake::Taken)
            },
            (None, _) => Adoption::Replaces(took),
        }
    }

    pub(crate) fn holders(
        &self,
        (chat, path): (&str, &DocumentPath),
    ) -> Vec<PaneId> {
        let workspace = (self.chats.workspaces)(chat);
        let shares = |held: &str| {
            held == chat
                || workspace
                    .as_deref()
                    .is_some_and(|w| (self.chats.workspaces)(held).as_deref() == Some(w))
        };
        self.panes
            .borrow()
            .iter()
            .filter(|(_, followed)| followed.target.file.as_ref() == Some(path))
            .filter(|(_, followed)| shares(&followed.target.owner))
            .map(|(pane, _)| pane.clone())
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Focusable as _, TestAppContext};
    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::document_request::DocumentRequest;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PANE, PATH, TEXT, landed, layout_with, panes_over, shown_in, shown_text,
    };
    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::shell::inbox::request::shell_request::ShellRequest;
    use crate::system::test_support::FakeDocuments;

    fn saved_as_told(
        heard: &async_channel::Receiver<ShellRequest>,
        (pane, saved): (&PaneId, &SavedFile),
    ) -> bool {
        let expected = ShellRequest::Document(DocumentRequest::SavedAs {
            pane: pane.clone(),
            saved: saved.clone(),
        });
        std::iter::from_fn(|| heard.try_recv().ok()).any(|told| told == expected)
    }

    #[gpui::test]
    fn an_untitled_pane_saved_as_a_file_writes_its_text_and_then_shows_that_file_clean(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"untitled": true})), None);
        let (view, window) = shown_in(&panes, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input("hi");
        let pane = PaneId::new(PANE).unwrap();
        assert_eq!(panes.untitled_chat(&pane).as_deref(), Some("c1"));
        let path = DocumentPath::new(PATH).unwrap();
        window.update(|_, cx| panes.save_as(&pane, &path, cx));
        assert_eq!(documents.writes(), [(PATH.to_owned(), "hi".to_owned())]);
        let saved = SavedFile {
            path,
            text: "hi".to_owned(),
            version: Some(FakeDocuments::version_of("hi")),
        };
        assert!(saved_as_told(&heard, (&pane, &saved)), "told");
        let file_pane = PaneId::new("f2").unwrap();
        window.update(|_, cx| panes.rebind((&pane, file_pane.clone()), &saved, cx));
        assert!(
            !panes.contains(&pane) && panes.contains(&file_pane),
            "rebound"
        );
        assert_eq!(panes.untitled_chat(&file_pane), None, "a file now");
        let clean = ShellRequest::Document(DocumentRequest::Dirty {
            pane: file_pane,
            dirty: false,
        });
        assert_eq!(
            heard.try_recv().ok(),
            Some(clean),
            "clean, told as the file pane"
        );
    }

    fn kind_once_saved_as(
        path: &str,
        cx: &mut TestAppContext,
    ) -> Option<panehost::PaneKind> {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, _heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"untitled": true})), None);
        let (_view, window) = shown_in(&panes, cx);
        let path = DocumentPath::new(path).unwrap();
        let saved = SavedFile {
            path,
            text: "hi".to_owned(),
            version: None,
        };
        let (pane, file_pane) = (PaneId::new(PANE).unwrap(), PaneId::new("f2").unwrap());
        window.update(|_, cx| panes.rebind((&pane, file_pane.clone()), &saved, cx));
        panes.kind_of(&file_pane)
    }

    #[gpui::test]
    fn an_untitled_pane_saved_as_markdown_shows_its_rich_view_as_develop_s_tab_does(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let cases = [
            ("notes.md", panehost::PaneKind::Web),
            (PATH, panehost::PaneKind::Native),
        ];
        for (path, kind) in cases {
            assert_eq!(kind_once_saved_as(path, cx), Some(kind), "{path}");
        }
    }

    #[gpui::test]
    fn a_file_pane_adopting_a_save_as_shows_the_written_text_saved_and_keeps_its_undo(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(PATH, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        landed(&panes, &heard);
        let (view, window) = shown_in(&panes, cx);
        let holder = PaneId::new(PANE).unwrap();
        let saved = SavedFile {
            path: DocumentPath::new(PATH).unwrap(),
            text: "written\n".to_owned(),
            version: None,
        };
        let untitled = PaneId::new("u1").unwrap();
        let both = SaveAsPanes {
            holder: &holder,
            untitled: &untitled,
        };
        let took = window.update(|_, cx| panes.adopt((both, &saved), cx));
        assert_eq!(took, Adoption::Replaces(DiskTake::Taken));
        assert_eq!(view.read_with(window, shown_text), "written\n");
        assert!(
            !view.read_with(window, |view, cx| view.document().read(cx).is_dirty(cx)),
            "clean"
        );
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        let undo =
            window.update(|_, cx| crate::system::test_support::keys_bound_to("input::Undo", cx));
        window.simulate_keystrokes(&undo);
        assert_eq!(view.read_with(window, shown_text), TEXT);
    }

    #[test]
    fn a_file_is_held_by_any_pane_on_it_in_the_same_workspace() {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, _heard) = panes_over(&documents);
        panes.follow(&layout_with(json!({"path": PATH})), None);
        let path = DocumentPath::new(PATH).unwrap();
        let other = DocumentPath::new("src/other.ts").unwrap();
        let holder = vec![PaneId::new(PANE).unwrap()];
        let cases = [
            (("c1", &path), holder.clone()),
            (("c2", &path), holder),
            (("c3", &path), vec![]),
            (("c2", &other), vec![]),
        ];
        for (asked, expected) in cases {
            assert_eq!(panes.holders(asked), expected, "{asked:?}");
        }
    }

    struct Both(Rc<EditorPanes>);

    impl gpui::Render for Both {
        fn render(
            &mut self,
            window: &mut gpui::Window,
            cx: &mut gpui::Context<'_, Self>,
        ) -> impl gpui::IntoElement {
            let drawn: Vec<_> = [PANE, UNTITLED]
                .iter()
                .filter_map(|pane| self.0.content(&PaneId::new(*pane).unwrap(), window, cx))
                .collect();
            gpui::ParentElement::children(gpui::div(), drawn)
        }
    }

    const UNTITLED: &str = "u1";

    fn with_untitled(mut layout: layout::Layout) -> layout::Layout {
        let instance = layout::PaneInstance {
            pane_id: PaneId::new(UNTITLED).unwrap(),
            type_id: protocol::PaneTypeId::new(EDITOR).unwrap(),
            params: protocol::Params::default()
                .with("threadId", "c1")
                .and_then(|params| params.with("fileId", "u1"))
                .unwrap(),
            state: protocol::PaneState::new(json!({"untitled": true})).unwrap(),
        };
        let add = layout::Command::AddTab {
            id: layout::TabId(2),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        crate::system::test_support::host_chat(&mut layout, layout::TabId(2), Some("c2"));
        let open = layout::Command::OpenPane {
            tab: layout::TabId(2),
            instance,
            placement: None,
        };
        layout.apply(open).unwrap();
        layout
    }

    fn typed(
        view: &gpui::Entity<editorview::EditorView>,
        (window, text): (&mut gpui::VisualTestContext, &str),
    ) {
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.simulate_input(text);
    }

    type Views = [gpui::Entity<editorview::EditorView>; 2];

    fn file_and_untitled_shown<'cx>(
        path: &str,
        cx: &'cx mut TestAppContext,
    ) -> (Rc<EditorPanes>, Views, &'cx mut gpui::VisualTestContext) {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(path, TEXT);
        let (panes, heard) = panes_over(&documents);
        panes.follow(&with_untitled(layout_with(json!({"path": path}))), None);
        landed(&panes, &heard);
        let drawn = Rc::clone(&panes);
        let (_root, window) = cx.add_window_view(|_, _| Both(drawn));
        window.run_until_parked();
        let file = PaneId::new(PANE).unwrap();
        window.update(|window, cx| panes.prepare(&file, window, cx));
        let views = [PANE, UNTITLED].map(|pane| {
            let panes = panes.panes.borrow();
            panes[&PaneId::new(pane).unwrap()].view().cloned().unwrap()
        });
        (panes, views, window)
    }

    fn shown_and_saved(
        view: &editorview::EditorView,
        cx: &App,
    ) -> (String, String) {
        (shown_text(view, cx), view.document().read(cx).saved_text())
    }

    #[gpui::test]
    fn text_typed_into_the_untitled_tab_during_the_write_stays_unsaved_in_the_file_pane(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let mine = format!("mine {TEXT}");
        let cases = [
            (
                "",
                Adoption::Replaces(DiskTake::Taken),
                ("late ", "written\n"),
            ),
            (
                "mine ",
                Adoption::Stays(DiskTake::Conflicted),
                (mine.as_str(), TEXT),
            ),
        ];
        let saved = SavedFile {
            path: DocumentPath::new(PATH).unwrap(),
            text: "written\n".to_owned(),
            version: None,
        };
        let (holder_pane, untitled_pane) =
            (PaneId::new(PANE).unwrap(), PaneId::new(UNTITLED).unwrap());
        let both = SaveAsPanes {
            holder: &holder_pane,
            untitled: &untitled_pane,
        };
        for (holder_typing, expected, (text, saved_text)) in cases {
            let (panes, [holder, untitled], window) = file_and_untitled_shown(PATH, cx);
            typed(&untitled, (window, "late "));
            typed(&holder, (window, holder_typing));
            let adopted = window.update(|_, cx| panes.adopt((both, &saved), cx));
            assert_eq!(adopted, expected);
            let held = holder.read_with(window, shown_and_saved);
            assert_eq!(held, (text.to_owned(), saved_text.to_owned()));
        }
    }

    #[gpui::test]
    fn an_open_markdown_page_is_given_the_text_typed_during_the_save_as(cx: &mut TestAppContext) {
        const README: &str = "README.md";
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(editorview::init);
        let (holder, untitled_pane) = (PaneId::new(PANE).unwrap(), PaneId::new(UNTITLED).unwrap());
        let both = SaveAsPanes {
            holder: &holder,
            untitled: &untitled_pane,
        };
        let saved = SavedFile {
            path: DocumentPath::new(README).unwrap(),
            text: "written\n".to_owned(),
            version: None,
        };
        for watch_came_first in [false, true] {
            let (panes, [_, untitled], window) = file_and_untitled_shown(README, cx);
            typed(&untitled, (window, "late "));
            let document = window.update(|_, cx| panes.document_of(&holder, cx));
            let document = document.expect("the open file");
            let read = watch_came_first.then_some(saved.text.as_str());
            read.inspect(|disk| watch_reads(&document, disk, window));
            let shown = window.read(|cx| document.read(cx).revision(cx));
            let adopted = window.update(|_, cx| panes.adopt((both, &saved), cx));
            let sent = Adoption::Replaces(DiskTake::Taken);
            assert_eq!(adopted, sent, "watch first: {watch_came_first}");
            let (text, revision) = window.read(|cx| panes.page_text(&holder, cx)).unwrap();
            assert_eq!(text, "late ");
            assert!(revision > shown, "an edit on the page's older text is told");
        }
    }

    fn watch_reads(
        document: &gpui::Entity<editorview::Document>,
        disk: &str,
        window: &mut gpui::VisualTestContext,
    ) {
        document.update(window, |document, cx| {
            let since = document.save_mark();
            document.take_disk_text((disk, since), cx);
        });
    }
}
