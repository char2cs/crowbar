use editor::Draft;
use gpui::{App, Entity};
use layout::{Command, Layout};
use protocol::{DocumentPath, PaneId, PaneState};
use serde_json::Value;
use store::FileMove;

use crate::Document;
use crate::panes::editor_panes::EditorPanes;

const PATH: &str = "path";
const NAME_TAKEN: &str =
    "Another file with unsaved text has that name, so this tab keeps the old one.";
const TEXT_STUCK: &str =
    "Its unsaved text could not move to the new name, so this tab keeps the old one.";

type Kept = (PaneId, &'static str);

impl EditorPanes {
    pub fn retarget(
        &self,
        layout: &Layout,
        moved: &FileMove,
        cx: &mut App,
    ) -> (Vec<Command>, Vec<Kept>) {
        let Some(workspace) = (self.chats.workspaces)(&moved.thread) else {
            return Default::default();
        };
        let inside = self.moved_panes(&workspace, (&moved.from, &moved.to));
        let judged = inside.into_iter().map(|(pane, path)| {
            let typed = self.own_text(&pane, cx).is_some();
            let taken = self.taken_at(&pane, (&workspace, &path), cx);
            (pane, path, (typed && taken, taken))
        });
        let (occupied, free): (Vec<_>, Vec<_>) = judged.partition(|(_, _, (held, _))| *held);
        let followed = free.into_iter().map(|(pane, path, (_, joins))| {
            let took = self.follow_file(&pane, (&workspace, &path), cx);
            let command = took.then(|| repointed(layout, pane.clone(), path.clone()));
            let command = command.flatten();
            let carries = command.is_some() && !joins;
            carries.then(|| self.carry_document(&pane, &path, cx));
            (pane, command)
        });
        let (taken, unwritten): (Vec<_>, Vec<_>) =
            followed.partition(|(_, command)| command.is_some());
        let occupied = occupied.into_iter().map(|(pane, _, _)| (pane, NAME_TAKEN));
        let unwritten = unwritten.into_iter().map(|(pane, _)| (pane, TEXT_STUCK));
        let commands = taken.into_iter().filter_map(|(_, command)| command);
        (commands.collect(), occupied.chain(unwritten).collect())
    }

    fn carry_document(
        &self,
        pane: &PaneId,
        path: &str,
        cx: &mut App,
    ) {
        let Some(document) = self.renamed(pane, path, cx) else {
            return;
        };
        document.update(cx, |document, cx| document.rebind(path, cx));
    }

    fn renamed(
        &self,
        pane: &PaneId,
        path: &str,
        cx: &App,
    ) -> Option<Entity<Document>> {
        let file = DocumentPath::new(path).ok()?;
        let mut panes = self.panes.borrow_mut();
        let followed = panes.get_mut(pane)?;
        let document = followed.document(cx)?;
        followed.told_gone = false;
        followed.target.file = Some(file);
        path.clone_into(&mut followed.target.label);
        followed.key = self.key_of(&followed.target);
        Some(document)
    }

    fn follow_file(
        &self,
        pane: &PaneId,
        (workspace, path): (&str, &str),
        cx: &App,
    ) -> bool {
        if let Err(error) = self.move_draft(pane, (workspace, path), cx) {
            tracing::warn!(%error, %pane, "a draft did not follow its file");
            return false;
        }
        true
    }

    fn taken_at(
        &self,
        pane: &PaneId,
        (workspace, path): (&str, &str),
        cx: &App,
    ) -> bool {
        let uri = editor::workspace_uri(workspace, path);
        if self.drafts.borrow().get(&uri).is_some() {
            return true;
        }
        let there = self.moved_panes(workspace, (path, path));
        let panes = self.panes.borrow();
        there.iter().any(|(other, _)| {
            let holds = panes.get(other).and_then(|followed| followed.document(cx));
            other != pane && holds.is_some()
        })
    }

    fn moved_panes(
        &self,
        workspace: &str,
        (from, to): (&str, &str),
    ) -> Vec<(PaneId, String)> {
        let panes = self.panes.borrow();
        let inside = panes.iter().filter(|(_, followed)| {
            let owner = (self.chats.workspaces)(&followed.target.chat);
            owner.as_deref() == Some(workspace)
        });
        inside
            .filter_map(|(pane, followed)| {
                let path = followed.target.file.as_ref()?.as_str();
                let below = path.strip_prefix(from)?;
                let whole = below.is_empty() || below.starts_with('/');
                whole.then(|| (pane.clone(), format!("{to}{below}")))
            })
            .collect()
    }

    fn move_draft(
        &self,
        pane: &PaneId,
        (workspace, path): (&str, &str),
        cx: &App,
    ) -> std::io::Result<()> {
        let Some(draft) = self.own_text(pane, cx) else {
            return Ok(());
        };
        let old = draft.uri.clone();
        let uri = editor::workspace_uri(workspace, path);
        self.write_draft(Draft { uri, ..draft })?;
        self.forget_drafts(Some(old));
        Ok(())
    }

    fn own_text(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> Option<Draft> {
        let panes = self.panes.borrow();
        let followed = panes.get(pane)?;
        let old = self.uri_at(followed);
        let stored = || self.drafts.borrow().get(old.as_deref()?).cloned();
        self.draft_of(followed, cx).or_else(stored)
    }
}

fn repointed(
    layout: &Layout,
    pane: PaneId,
    path: String,
) -> Option<Command> {
    let mut state = layout.pane(&pane)?.state.as_value().clone();
    state
        .as_object_mut()?
        .insert(PATH.to_owned(), Value::String(path));
    let state = PaneState::new(state)
        .inspect_err(|error| tracing::warn!(%error, %pane, "a moved file has no pane state"))
        .ok()?;
    Some(Command::SetPaneState { pane, state })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use serde_json::json;

    use super::*;
    use crate::panes::editor_panes::tests::{
        PANE, PATH as FILE, TEXT, layout_in, panes_over, typed_and_kept, with_pane,
    };
    use crate::panes::fake::fake_documents::FakeDocuments;
    use crate::panes::fake::memory_draft_file::memory_drafts;

    fn check_move(
        cx: &mut TestAppContext,
        (from, to): (&str, &str),
        expected: &str,
    ) {
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(FILE, TEXT);
        let panes = typed_and_kept(&documents, cx);
        let layout = layout_in("c1", json!({"path": FILE}));
        panes.follow(&layout, None);
        let moved = FileMove {
            thread: "c1".into(),
            from: from.into(),
            to: to.into(),
        };
        let (commands, _) = cx.update(|cx| panes.retarget(&layout, &moved, cx));
        let [Command::SetPaneState { pane, state }] = commands.as_slice() else {
            panic!("one pane is repointed: {commands:?}");
        };
        assert_eq!(pane.as_str(), PANE);
        assert_eq!(state.as_value()["path"], json!(expected));
        let drafts = memory_drafts(&documents.drafts());
        let old = editor::workspace_uri("w1", FILE);
        let new = editor::workspace_uri("w1", expected);
        assert!(drafts.get(&old).is_none(), "{from}");
        assert!(drafts.get(&new).is_some(), "{from}");
    }

    #[gpui::test]
    fn a_renamed_file_or_folder_takes_its_open_tab_and_typed_text_along(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let folder = FILE.split('/').next().unwrap();
        let below = FILE.strip_prefix(folder).unwrap();
        check_move(cx, (FILE, "renamed.ts"), "renamed.ts");
        check_move(cx, (folder, "moved"), &format!("moved{below}"));
    }

    fn moving(to: &str) -> FileMove {
        FileMove {
            thread: "c1".into(),
            from: FILE.into(),
            to: to.into(),
        }
    }

    #[gpui::test]
    fn a_file_renamed_onto_one_open_with_unsaved_text_stays_where_it_is(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(FILE, TEXT);
        let panes = typed_and_kept(&documents, cx);
        let other = editor::workspace_uri("w1", "b.ts");
        let theirs = Draft {
            uri: other.clone(),
            text: "theirs".into(),
            saved_text: String::new(),
            detached: false,
            version: None,
            sent: editor::SentTexts::default(),
        };
        panes.write_draft(theirs).unwrap();
        let layout = with_pane(
            layout_in("c1", json!({"path": FILE})),
            ("f2", "c2"),
            json!({"path": "b.ts"}),
        );
        panes.follow(&layout, None);
        let (commands, kept) = cx.update(|cx| panes.retarget(&layout, &moving("b.ts"), cx));
        assert!(commands.is_empty(), "{commands:?}");
        assert_eq!(kept, [(PaneId::new(PANE).unwrap(), NAME_TAKEN)]);
        let drafts = memory_drafts(&documents.drafts());
        assert_eq!(
            drafts.get(&other).map(|draft| draft.text.as_str()),
            Some("theirs")
        );
        assert!(drafts.get(&editor::workspace_uri("w1", FILE)).is_some());
    }

    #[gpui::test]
    fn a_stored_draft_with_no_tab_is_not_written_over(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(FILE, TEXT);
        let panes = typed_and_kept(&documents, cx);
        let other = editor::workspace_uri("w1", "b.ts");
        let rescued = Draft {
            uri: other.clone(),
            text: "rescued".into(),
            saved_text: String::new(),
            detached: true,
            version: None,
            sent: editor::SentTexts::default(),
        };
        panes.write_draft(rescued).unwrap();
        let layout = layout_in("c1", json!({"path": FILE}));
        panes.follow(&layout, None);
        let commands = cx
            .update(|cx| panes.retarget(&layout, &moving("b.ts"), cx))
            .0;
        assert!(commands.is_empty(), "{commands:?}");
        let kept = panes
            .drafts
            .borrow()
            .get(&other)
            .map(|draft| draft.text.clone());
        assert_eq!(kept.as_deref(), Some("rescued"));
    }

    #[gpui::test]
    fn a_clean_tab_follows_onto_a_name_that_holds_a_stored_draft(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, _heard) = panes_over(&documents);
        let rescued = Draft {
            uri: editor::workspace_uri("w1", "b.ts"),
            text: "rescued".into(),
            saved_text: String::new(),
            detached: true,
            version: None,
            sent: editor::SentTexts::default(),
        };
        panes.write_draft(rescued).unwrap();
        let layout = layout_in("c1", json!({"path": FILE}));
        panes.follow(&layout, None);
        let (commands, kept) = cx.update(|cx| panes.retarget(&layout, &moving("b.ts"), cx));
        assert_eq!(commands.len(), 1, "{commands:?}");
        assert_eq!(kept, []);
    }

    #[gpui::test]
    fn a_tab_is_not_moved_onto_a_file_open_in_a_live_document(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.loading("c2");
        documents.holding(FILE, TEXT);
        documents.holding("b.ts", "theirs");
        let panes = typed_and_kept(&documents, cx);
        let layout = with_pane(
            layout_in("c1", json!({"path": FILE})),
            ("f2", "c2"),
            json!({"path": "b.ts"}),
        );
        panes.follow(&layout, None);
        let theirs = PaneId::new("f2").unwrap();
        panes.land(&theirs, Ok("theirs".into()));
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        window.update(|window, cx| panes.content(&theirs, window, cx));
        let commands = window
            .update(|_, cx| panes.retarget(&layout, &moving("b.ts"), cx))
            .0;
        assert!(commands.is_empty(), "{commands:?}");
    }

    #[gpui::test]
    fn a_tab_whose_text_cannot_be_written_under_the_new_path_stays(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(FILE, TEXT);
        let panes = typed_and_kept(&documents, cx);
        let layout = layout_in("c1", json!({"path": FILE}));
        panes.follow(&layout, None);
        documents.drafts().refuse_writes();
        let (commands, kept) = cx.update(|cx| panes.retarget(&layout, &moving("b.ts"), cx));
        assert!(commands.is_empty(), "{commands:?}");
        assert_eq!(kept, [(PaneId::new(PANE).unwrap(), TEXT_STUCK)]);
    }

    #[gpui::test]
    fn a_renamed_file_s_tab_keeps_its_document_and_so_its_undo_history(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(FILE, TEXT);
        let panes = typed_and_kept(&documents, cx);
        panes.follow(&layout_in("c1", json!({"path": FILE})), None);
        let pane = PaneId::new(PANE).unwrap();
        panes.land(&pane, Ok(TEXT.into()));
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        window.update(|window, cx| panes.content(&pane, window, cx));
        let held = window.update(|_, cx| panes.document_of(&pane, cx));
        let layout = layout_in("c1", json!({"path": FILE}));
        window.update(|_, cx| panes.retarget(&layout, &moving("b.ts"), cx));
        panes.follow(&layout_in("c1", json!({"path": "b.ts"})), None);
        let after = window.update(|_, cx| panes.document_of(&pane, cx));
        assert!(held.is_some() && after == held, "{after:?}");
        let path = window.update(|_, cx| held.map(|held| held.read(cx).path().to_owned()));
        assert_eq!(path.as_deref(), Some("b.ts"));
    }

    #[gpui::test]
    fn a_clean_tab_renamed_onto_an_open_file_shares_that_document(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.loading("c2");
        let (panes, _heard) = panes_over(&documents);
        let layout = with_pane(
            layout_in("c1", json!({"path": FILE})),
            ("f2", "c2"),
            json!({"path": "b.ts"}),
        );
        panes.follow(&layout, None);
        let [mine, theirs] = [PANE, "f2"].map(|pane| PaneId::new(pane).unwrap());
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        for pane in [&mine, &theirs] {
            panes.land(pane, Ok(TEXT.into()));
            window.update(|window, cx| panes.content(pane, window, cx));
        }
        window.update(|_, cx| panes.retarget(&layout, &moving("b.ts"), cx));
        let renamed = with_pane(
            layout_in("c1", json!({"path": "b.ts"})),
            ("f2", "c2"),
            json!({"path": "b.ts"}),
        );
        panes.follow(&renamed, None);
        panes.land(&mine, Ok(TEXT.into()));
        window.update(|window, cx| panes.content(&mine, window, cx));
        let held = window.update(|_, cx| [&mine, &theirs].map(|pane| panes.document_of(pane, cx)));
        assert!(held[0].is_some() && held[0] == held[1], "{held:?}");
    }

    #[gpui::test]
    fn a_tab_still_loading_keeps_its_old_target_so_it_is_read_again(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, _heard) = panes_over(&documents);
        let layout = layout_in("c1", json!({"path": FILE}));
        panes.follow(&layout, None);
        let (commands, _) = cx.update(|cx| panes.retarget(&layout, &moving("b.ts"), cx));
        assert_eq!(commands.len(), 1, "{commands:?}");
        let pane = PaneId::new(PANE).unwrap();
        assert_eq!(panes.file_name(&pane).as_deref(), Some("pricing.ts"));
    }

    #[gpui::test]
    fn a_renamed_file_is_no_longer_told_as_gone(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        cx.update(crate::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        documents.holding(FILE, TEXT);
        let panes = typed_and_kept(&documents, cx);
        let layout = layout_in("c1", json!({"path": FILE}));
        panes.follow(&layout, None);
        let pane = PaneId::new(PANE).unwrap();
        panes.land(&pane, Ok(TEXT.into()));
        let (_root, window) = cx.add_window_view(|_, _| gpui::Empty);
        window.update(|window, cx| panes.content(&pane, window, cx));
        panes.panes.borrow_mut().get_mut(&pane).unwrap().told_gone = true;
        window.update(|_, cx| panes.retarget(&layout, &moving("b.ts"), cx));
        assert!(!panes.is_gone(&pane));
    }
}
