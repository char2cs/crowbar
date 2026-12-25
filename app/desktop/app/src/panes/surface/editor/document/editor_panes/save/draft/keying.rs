use gpui::App;
use protocol::PaneId;

use crate::panes::surface::editor::document::editor_panes::load::follow::document_key::DocumentKey;
use crate::panes::surface::editor::document::editor_panes::load::follow::followed::Followed;
use crate::panes::surface::editor::document::editor_panes::load::land::landed::Landed;
use crate::panes::surface::editor::document::editor_panes::load::land::pane_phase::PanePhase;
use crate::panes::surface::editor::document::editor_panes::view::show::pane_view::PaneView;
use crate::panes::surface::editor::document::editor_panes::{EditorPanes, EditorTarget};

impl EditorPanes {
    pub(crate) fn uri_at(
        &self,
        followed: &Followed,
    ) -> Option<String> {
        self.key_at(followed).map(|key| key.uri)
    }

    pub(super) fn key_at(
        &self,
        followed: &Followed,
    ) -> Option<DocumentKey> {
        self.key_of(&followed.target)
            .or_else(|| followed.key.clone())
    }

    pub(crate) fn uri_of(
        &self,
        target: &EditorTarget,
    ) -> Option<String> {
        self.key_of(target).map(|key| key.uri)
    }

    pub(crate) fn key_of(
        &self,
        target: &EditorTarget,
    ) -> Option<DocumentKey> {
        let file = target.file.as_ref()?;
        if file.is_host() {
            return Some(host_key(file.as_str()));
        }
        let workspace = (self.chats.workspaces)(&target.chat)?;
        Some(DocumentKey {
            uri: editor::workspace_uri(&workspace, file.as_str()),
            workspace: Some(workspace),
        })
    }

    pub(crate) fn file_name(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let panes = self.panes.borrow();
        let file = panes.get(pane)?.target.file.as_ref()?.as_str();
        Some(file.rsplit('/').next().unwrap_or(file).to_owned())
    }

    pub(crate) fn is_gone(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        panes.get(pane).is_some_and(|followed| followed.told_gone)
    }

    pub(crate) fn never_read(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        let followed = panes.get(pane);
        followed.is_some_and(|followed| matches!(followed.phase, PanePhase::Waiting))
    }

    pub(crate) fn show_kept_draft(
        &self,
        pane: &PaneId,
    ) {
        let mut panes = self.panes.borrow_mut();
        let Some(followed) = panes.get_mut(pane) else {
            return;
        };
        let Some(key) = orphan_key(&followed.target) else {
            return;
        };
        let Some(draft) = self.drafts.borrow().get(&key.uri).cloned() else {
            return;
        };
        let landed = Landed {
            draft: Some(draft),
            ..Landed::default()
        };
        landed.tell_dirty((pane, &self.requests));
        self.source_shown.show(key.uri.clone(), PaneView::Source);
        followed.key = Some(key);
        followed.phase = PanePhase::Read(landed);
    }

    pub(crate) fn write_new(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) {
        self.found(pane);
        if let Some(document) = self.document_of(pane, cx) {
            document.update(cx, |document, _| document.rebase(None));
        }
        self.write(pane, cx);
    }

    pub(crate) fn found(
        &self,
        pane: &PaneId,
    ) {
        if let Some(followed) = self.panes.borrow_mut().get_mut(pane) {
            followed.told_gone = false;
        }
    }
}

fn orphan_key(target: &EditorTarget) -> Option<DocumentKey> {
    let file = target.file.as_ref().filter(|_| target.preview.is_none())?;
    if file.is_host() {
        return Some(host_key(file.as_str()));
    }
    Some(DocumentKey {
        uri: editor::workspace_uri(&target.chat, file.as_str()),
        workspace: Some(target.chat.clone()),
    })
}

fn host_key(path: &str) -> DocumentKey {
    DocumentKey {
        uri: editor::host_uri(path),
        workspace: None,
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use serde_json::json;

    use super::*;
    use crate::panes::surface::editor::document::editor_panes::tests::{
        PATH, layout_in, panes_over,
    };
    use crate::system::test_support::FakeDocuments;

    type Case = (&'static str, &'static str, Option<Option<&'static str>>);

    const HOSTS_FILE: &str = "/etc/hosts";

    const CASES: [Case; 3] = [
        ("c1", PATH, Some(Some("w1"))),
        ("c9", PATH, None),
        ("c9", HOSTS_FILE, Some(None)),
    ];

    fn target_of(
        chat: &str,
        path: &str,
    ) -> EditorTarget {
        let state = json!({"path": path, "absolute": path.starts_with('/')});
        let layout = layout_in(chat, state);
        let pane = layout.tabs()[0].pane_ids().pop().unwrap();
        EditorTarget::of(layout.pane(&pane).unwrap()).unwrap()
    }

    #[test]
    fn a_file_is_keyed_by_its_workspace_and_a_host_file_by_its_path_alone() {
        let documents = Rc::new(FakeDocuments::default());
        let (panes, _heard) = panes_over(&documents);
        for (chat, path, expected) in CASES {
            let key = panes.key_of(&target_of(chat, path));
            let held = key.map(|key| key.workspace);
            let expected = expected.map(|workspace| workspace.map(str::to_owned));
            assert_eq!(held, expected, "{chat} {path}");
        }
    }
}
