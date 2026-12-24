use editor::Draft;
use gpui::App;
use layout::{Command, Layout};
use protocol::{PaneId, PaneState};
use serde_json::Value;
use store::FileMove;

use crate::panes::surface::editor::document::editor_panes::EditorPanes;

const PATH: &str = "path";

impl EditorPanes {
    pub(crate) fn retarget(
        &self,
        layout: &Layout,
        moved: &FileMove,
        cx: &App,
    ) -> Vec<Command> {
        let Some(workspace) = (self.chats.workspaces)(&moved.thread) else {
            return Vec::new();
        };
        let inside = self.moved_panes(&workspace, (&moved.from, &moved.to));
        inside
            .into_iter()
            .filter_map(|(pane, path)| {
                self.move_draft(&pane, (&workspace, &path), cx);
                repointed(layout, pane, path)
            })
            .collect()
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
    ) {
        self.keep_draft(pane, cx);
        let panes = self.panes.borrow();
        let old = panes.get(pane).and_then(|followed| self.uri_at(followed));
        let Some(old) = old else {
            return;
        };
        let Some(draft) = self.drafts.borrow().get(&old).cloned() else {
            return;
        };
        let moved = Draft {
            uri: editor::workspace_uri(workspace, path),
            ..draft
        };
        if let Err(error) = self.rekey(moved, &old) {
            tracing::warn!(%error, %pane, "a draft did not follow its file");
        }
    }

    fn rekey(
        &self,
        moved: Draft,
        old: &str,
    ) -> std::io::Result<()> {
        self.write_draft(moved)?;
        self.drafts.borrow_mut().discard(old)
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
        PANE, PATH as FILE, TEXT, layout_in, typed_and_kept,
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
        let commands = cx.update(|cx| panes.retarget(&layout, &moved, cx));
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
}
