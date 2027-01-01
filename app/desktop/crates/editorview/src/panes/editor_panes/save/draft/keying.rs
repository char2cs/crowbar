use gpui::App;
use protocol::PaneId;

use crate::panes::documents::document_request::DocumentRequest;
use crate::panes::editor_panes::EditorPanes;
use crate::panes::editor_panes::editor_target::EditorTarget;
use crate::panes::editor_panes::load::follow::document_key::DocumentKey;
use crate::panes::editor_panes::load::follow::followed::Followed;
use crate::panes::editor_panes::load::land::pane_phase::PanePhase;

impl EditorPanes {
    pub fn uri_at(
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

    pub fn uri_of(
        &self,
        target: &EditorTarget,
    ) -> Option<String> {
        self.key_of(target).map(|key| key.uri)
    }

    pub fn key_of(
        &self,
        target: &EditorTarget,
    ) -> Option<DocumentKey> {
        let Some(file) = &target.file else {
            return self.unnamed_key(target);
        };
        if file.is_host() {
            return Some(host_key(file.as_str()));
        }
        let workspace = (self.chats.workspaces)(&target.chat)?;
        Some(DocumentKey {
            uri: editor::workspace_uri(&workspace, file.as_str()),
            workspace: Some(workspace),
        })
    }

    pub fn file_name(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let panes = self.panes.borrow();
        let file = panes.get(pane)?.target.file.as_ref()?.as_str();
        Some(file.rsplit('/').next().unwrap_or(file).to_owned())
    }

    pub fn is_gone(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        panes.get(pane).is_some_and(|followed| followed.told_gone)
    }

    pub fn never_read(
        &self,
        pane: &PaneId,
    ) -> bool {
        let panes = self.panes.borrow();
        let followed = panes.get(pane);
        followed.is_some_and(|followed| matches!(followed.phase, PanePhase::Waiting))
    }

    pub fn write_new(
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

    pub fn found(
        &self,
        pane: &PaneId,
    ) {
        self.compared(pane);
        if let Some(followed) = self.panes.borrow_mut().get_mut(pane) {
            followed.told_gone = false;
        }
    }
}

pub(crate) fn orphan_key(target: &EditorTarget) -> Option<DocumentKey> {
    let file = target.file.as_ref().filter(|_| target.preview.is_none())?;
    if file.is_host() {
        return Some(host_key(file.as_str()));
    }
    Some(DocumentKey {
        uri: editor::workspace_uri(&target.chat, file.as_str()),
        workspace: Some(target.chat.clone()),
    })
}

pub(crate) fn not_compared() -> DocumentRequest {
    let title = "File not saved".to_owned();
    let reason = "The file on disk has not been compared yet. Your changes are kept.".to_owned();
    DocumentRequest::Said(store::Outcome::Refused { title, reason })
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
    use crate::panes::editor_panes::tests::{PATH, layout_in, panes_over};
    use crate::panes::fake::fake_documents::FakeDocuments;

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
