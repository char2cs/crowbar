use editor::Draft;
use gpui::App;
use layout::{Command, Layout};
use protocol::{PaneId, PaneState};
use serde_json::Value;
use store::FileMove;

use crate::panes::surface::editor::document::editor_panes::EditorPanes;

const PATH: &str = "path";
const NAME_TAKEN: &str =
    "Another file with unsaved text has that name, so this tab keeps the old one.";
const TEXT_STUCK: &str =
    "Its unsaved text could not move to the new name, so this tab keeps the old one.";

type Kept = (PaneId, &'static str);

impl EditorPanes {
    pub(crate) fn retarget(
        &self,
        layout: &Layout,
        moved: &FileMove,
        cx: &App,
    ) -> (Vec<Command>, Vec<Kept>) {
        let Some(workspace) = (self.chats.workspaces)(&moved.thread) else {
            return Default::default();
        };
        let inside = self.moved_panes(&workspace, (&moved.from, &moved.to));
        let judged = inside.into_iter().map(|(pane, path)| {
            let typed = self.own_text(&pane, cx).is_some();
            let held = typed && self.taken_at(&pane, (&workspace, &path), cx);
            (pane, path, held)
        });
        let (occupied, free): (Vec<_>, Vec<_>) = judged.partition(|(_, _, held)| *held);
        let followed = free.into_iter().map(|(pane, path, _)| {
            let took = self.follow_file(&pane, (&workspace, &path), cx);
            let command = took.then(|| repointed(layout, pane.clone(), path));
            (pane, command.flatten())
        });
        let (taken, unwritten): (Vec<_>, Vec<_>) =
            followed.partition(|(_, command)| command.is_some());
        let occupied = occupied.into_iter().map(|(pane, _, _)| (pane, NAME_TAKEN));
        let unwritten = unwritten.into_iter().map(|(pane, _)| (pane, TEXT_STUCK));
        let commands = taken.into_iter().filter_map(|(_, command)| command);
        (commands.collect(), occupied.chain(unwritten).collect())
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
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PANE, PATH as FILE, TEXT, layout_in, panes_over, typed_and_kept, with_pane,
    };
    use crate::system::test_support::{FakeDocuments, memory_drafts};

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
        cx.update(editorview::init);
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
        cx.update(editorview::init);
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
        cx.update(editorview::init);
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
        cx.update(editorview::init);
        let documents = Rc::new(FakeDocuments::default());
        documents.loading("c1");
        let (panes, _heard) = panes_over(&documents);
        let rescued = Draft {
            uri: editor::workspace_uri("w1", "b.ts"),
            text: "rescued".into(),
            saved_text: String::new(),
            detached: true,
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
        cx.update(editorview::init);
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
        cx.update(editorview::init);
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
}
