use std::borrow::Cow;

use serde_json::Value;

use crate::panes::surface::kinds::core::core_panes::THREAD_ID;

const CORE_REVIEW: &str = "core.review";
const GIT_TAB: &str = "ext.git.review";
const PARAMS: &str = "params";

pub(super) fn as_git_tabs(stored: &[u8]) -> serde_json::Result<Cow<'_, [u8]>> {
    let mut document: Value = serde_json::from_slice(stored)?;
    let shown = git_tab_params(&document);
    let open = entries(&mut document, "tabs").flat_map(panes_of);
    let open = renamed(open.filter(|pane| !shown.contains(&pane[PARAMS])));
    let files = entries(&mut document, "closed").filter_map(|item| item.get_mut("file"));
    let files = renamed(files);
    let views = entries(&mut document, "closed").filter_map(|item| item.pointer_mut("/view/tab"));
    let views = renamed(views.flat_map(panes_of));
    if open + files + views == 0 {
        return Ok(Cow::Borrowed(stored));
    }
    serde_json::to_vec(&document).map(Cow::Owned)
}

fn git_tab_params(document: &Value) -> Vec<Value> {
    let tabs = document.get("tabs").and_then(Value::as_array);
    let panes = tabs.into_iter().flatten();
    let panes = panes.filter_map(|tab| tab.get("panes").and_then(Value::as_object));
    let shown = panes.flat_map(serde_json::Map::values);
    let shown = shown.filter(|pane| pane["type"] == GIT_TAB);
    shown.map(|pane| pane[PARAMS].clone()).collect()
}

fn entries<'a>(
    document: &'a mut Value,
    list: &str,
) -> impl Iterator<Item = &'a mut Value> {
    let held = document.get_mut(list).and_then(Value::as_array_mut);
    held.into_iter().flatten()
}

fn panes_of(tab: &mut Value) -> impl Iterator<Item = &mut Value> {
    let panes = tab.get_mut("panes").and_then(Value::as_object_mut);
    panes.into_iter().flat_map(serde_json::Map::values_mut)
}

fn renamed<'a>(panes: impl Iterator<Item = &'a mut Value>) -> usize {
    let kinds = panes.filter_map(threaded_review_kind);
    kinds.map(|kind| *kind = Value::from(GIT_TAB)).count()
}

fn threaded_review_kind(pane: &mut Value) -> Option<&mut Value> {
    pane.get(PARAMS)?.get(THREAD_ID)?;
    pane.get_mut("type").filter(|kind| **kind == CORE_REVIEW)
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::rc::Rc;
    use std::sync::Arc;

    use layout::{Tab, TabId};
    use panehost::PaneTables;
    use protocol::PaneId;
    use serde_json::{Value, json};
    use webview::MockPlatform;

    use crate::panes::strip::ide::closed::closed_item::ClosedItem;
    use crate::shell::shell_state::ShellState;
    use crate::shell::shell_state::session::persistence::disk::loaded_layout::LoadedLayout;
    use crate::system::test_support::{
        FakeSpace, GIT_REVIEW, LAYOUT_PATH, MemoryFiles, git_review, local, mock_host_over,
        sync_shown,
    };

    fn pane((id, type_id, thread): (&str, &str, Option<&str>)) -> Value {
        let params = thread.map_or_else(|| json!({}), |thread| json!({ "threadId": thread }));
        json!({"paneId": id, "type": type_id, "params": params, "state": {"path": "a.rs"}})
    }

    fn tab(
        id: u64,
        (chat, reviews): (&str, &[Value]),
    ) -> Value {
        let mut panes = json!({ chat: pane((chat, "core.chat", Some(chat))) });
        let mut ids = Vec::new();
        for review in reviews {
            let id = review["paneId"].as_str().unwrap();
            panes[id] = review.clone();
            ids.push(id);
        }
        let tree = json!({"node": "leaf", "chat": chat, "tabs": ids, "active": ids.first(),
            "pinned": 0, "editorOpen": true, "chatSelected": false});
        json!({"id": id, "title": "", "space": "", "panes": panes, "tree": tree, "focused": ids.first()})
    }

    fn file(review: (&str, &str, Option<&str>)) -> Value {
        let mut spec = pane(review);
        spec.as_object_mut().unwrap().remove("paneId");
        json!({ "file": spec })
    }

    fn saved(open: &[Value]) -> Arc<MemoryFiles> {
        let closed_tab = tab(2, ("t3", &[pane(("r3", "core.review", Some("t3")))]));
        let document = json!({
            "version": layout::SCHEMA_VERSION,
            "tabs": [tab(1, ("t1", open))],
            "shown": {"": 1},
            "closed": [
                file(("r2", "core.review", Some("t2"))),
                {"view": {"tab": closed_tab, "at": 0}},
                file(("r4", "core.review", None)),
            ],
        });
        let files = Arc::new(MemoryFiles::default());
        files.seed(Path::new(LAYOUT_PATH), &document.to_string());
        files
    }

    fn loaded(open: &[Value]) -> LoadedLayout {
        let restored = saved(open).store().load_or_quarantine().unwrap();
        assert_eq!(restored.quarantined, None, "the layout still loads");
        restored.tidied()
    }

    fn kinds(tab: &Tab) -> Vec<String> {
        let held = tab.pane_ids().into_iter();
        let held = held.filter_map(|id| tab.pane(&id).cloned());
        held.map(|pane| {
            let state = pane.state.as_value()["path"].as_str().unwrap_or_default();
            let thread = pane.params.get("threadId").unwrap_or_default();
            format!(
                "{}:{}:{thread}:{state}",
                pane.pane_id,
                pane.type_id.as_str()
            )
        })
        .collect()
    }

    fn closed_kinds(item: &ClosedItem) -> Vec<String> {
        match item {
            ClosedItem::Pane(spec) => vec![spec.type_id.as_str().to_owned()],
            ClosedItem::View(closed) => kinds(&closed.tab),
        }
    }

    type Spec = (&'static str, &'static str, Option<&'static str>);

    type Case = (&'static str, [Spec; 2], [&'static str; 2], &'static str);

    const CASES: [Case; 2] = [
        (
            "a review with a thread is git's, one without is closed",
            [
                ("r1", "core.review", Some("t1")),
                ("o1", "core.review", None),
            ],
            ["t1:core.chat:t1:a.rs", "r1:ext.git.review:t1:a.rs"],
            "o1",
        ),
        (
            "a review git's tab already shows is not opened twice",
            [
                ("g1", GIT_REVIEW, Some("t1")),
                ("r1", "core.review", Some("t1")),
            ],
            ["t1:core.chat:t1:a.rs", "g1:ext.git.review:t1:a.rs"],
            "r1",
        ),
    ];

    #[test]
    fn a_saved_review_returns_as_git_s_tab_where_it_was_open_or_closed() {
        for (name, open, shown, gone) in CASES {
            let restored = loaded(&open.map(pane));
            let tab = restored.layout.tab(TabId(1)).unwrap();
            assert_eq!(kinds(tab), shown, "{name}");
            let dropped = restored.dropped.iter().map(|pane| pane.pane_id.as_str());
            assert_eq!(dropped.collect::<Vec<_>>(), [gone], "{name}");
            let closed: Vec<Vec<String>> = restored.closed.iter().map(closed_kinds).collect();
            let expected = [
                vec![GIT_REVIEW],
                vec!["t3:core.chat:t3:a.rs", "r3:ext.git.review:t3:a.rs"],
                vec!["core.review"],
            ];
            assert_eq!(closed, expected, "{name}: closed history");
        }
    }

    fn pages(mock: &MockPlatform) -> Vec<String> {
        let calls = mock.calls().into_iter();
        let pages = calls.filter_map(|call| match call {
            webview::Call::Create { url, .. } | webview::Call::Navigate { url, .. } => Some(url),
            _ => None,
        });
        pages.filter(|url| url.contains("#review")).collect()
    }

    #[test]
    fn the_restored_review_mounts_git_s_page_once_git_declares_the_tab() {
        let files = saved(&[pane(("r1", "core.review", Some("t1")))]);
        let mock = Rc::new(MockPlatform::default());
        let tables = PaneTables::default();
        let host = mock_host_over(&mock, tables.clone());
        let space = Rc::new(FakeSpace::default());
        let mut shell = ShellState::new(host, files.store(), space).unwrap();
        sync_shown(&mut shell);
        assert_eq!(pages(&mock), Vec::<String>::new(), "git is not read yet");
        assert_eq!(shell.withdrawn_extension_tabs(), [], "and nothing closes");
        tables.ide_tabs.declare(&local(), [git_review()]);
        sync_shown(&mut shell);
        assert_eq!(pages(&mock).len(), 1, "git's page: {:?}", mock.calls());
        let review = PaneId::new("r1").unwrap();
        let mounted = shell
            .host()
            .type_of(&review)
            .map(protocol::PaneTypeId::as_str);
        assert_eq!(mounted, Some(GIT_REVIEW));
    }
}
