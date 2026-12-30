use layout::{Command, Layout, PaneInstance, Tab};
use protocol::PaneId;

use crate::panes::strip::tracking::focus::ide_owner::owner_of_params;
use crate::panes::surface::kinds::core::core_panes::{CONSOLE, TERMINAL};

const NEW_TAB_PAGE: &str = "core.newtab";
const REVIEW_PAGE: &str = "core.review";

pub(crate) fn without_retired(mut layout: Layout) -> (Layout, Vec<PaneInstance>) {
    let panes: Vec<PaneId> = layout
        .tabs()
        .iter()
        .flat_map(Tab::pane_ids)
        .filter(|pane| is_retired(&layout, pane))
        .collect();
    if panes.is_empty() {
        return (layout, Vec::new());
    }
    let retired = panes.iter().filter_map(|pane| layout.pane(pane).cloned());
    let retired: Vec<PaneInstance> = retired.collect();
    if let Err(error) = layout.apply(Command::ClosePanes { panes }) {
        tracing::warn!(%error, "could not drop the saved panes that no longer exist");
        return (layout, Vec::new());
    }
    (layout, retired)
}

fn is_retired(
    layout: &Layout,
    pane: &PaneId,
) -> bool {
    layout.pane(pane).is_some_and(|found| {
        let kind = found.type_id.as_str();
        let ownerless = owner_of_params(&found.params).is_none();
        kind == NEW_TAB_PAGE
            || kind == REVIEW_PAGE
            || ((kind == TERMINAL || kind == CONSOLE) && ownerless)
    })
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::rc::Rc;
    use std::sync::Arc;

    use layout::{Command, Layout, PaneInstance, Tab, TabId};
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use crate::panes::strip::tracking::dirty::retired_panes::without_retired;
    use crate::panes::strip::tracking::dirty::saved_pane::SavedPane;
    use crate::shell::shell_state::ShellState;
    use crate::system::test_support::{FakeSpace, LAYOUT_PATH, MemoryFiles, mock_host};

    const fn saved_pane(
        name: &'static str,
        kind: &'static str,
        key: &'static str,
    ) -> SavedPane {
        SavedPane { name, kind, key }
    }

    fn open(SavedPane { name, kind, key }: SavedPane) -> Command {
        let instance = PaneInstance {
            pane_id: PaneId::new(name).unwrap(),
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default().with(key, name).unwrap(),
            state: PaneState::default(),
        };
        Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        }
    }

    fn saved(panes: &[SavedPane]) -> Arc<MemoryFiles> {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        for pane in panes {
            layout.apply(open(*pane)).unwrap();
        }
        let files = Arc::new(MemoryFiles::default());
        let stored = String::from_utf8(layout::store(&layout, &[]).unwrap()).unwrap();
        files.seed(Path::new(LAYOUT_PATH), &stored);
        files
    }

    fn loaded(panes: &[SavedPane]) -> (Vec<String>, Vec<String>) {
        let files = saved(panes);
        let host = mock_host(&Rc::new(webview::MockPlatform::default()));
        let space = Rc::new(FakeSpace::default());
        let shell = ShellState::new(host, files.store(), space).unwrap();
        let panes = shell.layout().tabs().iter().flat_map(Tab::pane_ids);
        let retired = shell.dropped().iter();
        let retired = retired.map(|pane| pane.pane_id.to_string());
        (
            panes.map(|pane| pane.to_string()).collect(),
            retired.collect(),
        )
    }

    #[test]
    fn a_saved_new_tab_page_or_review_pane_or_a_terminal_or_console_with_no_chat_is_closed_on_load()
    {
        let cases = [
            saved_pane("n1", "core.newtab", "threadId"),
            saved_pane("h1", "core.terminal", "projectId"),
            saved_pane("k1", "core.console", "unowned"),
            saved_pane("r1", "core.review", "unowned"),
        ];
        for retired in cases {
            let kept = [
                saved_pane("c1", "core.chat", "threadId"),
                saved_pane("t1", "core.terminal", "threadId"),
                saved_pane("k2", "core.console", "threadId"),
            ];
            let panes = [kept[0], retired, kept[1], kept[2]];
            let (open, closed) = loaded(&panes);
            assert_eq!(open, ["c1", "t1", "k2"], "{retired:?}");
            assert_eq!(closed, [retired.name], "{retired:?}");
        }
    }

    #[test]
    fn a_terminal_beside_a_row_s_page_comes_back() {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        let page = saved_pane("f1", "core.folder", "folderId");
        layout.apply(open(page)).unwrap();
        let params = Params::default()
            .with("folderId", "f1")
            .and_then(|params| params.with("spaceId", "p1"))
            .unwrap();
        let instance = PaneInstance {
            pane_id: PaneId::new("t1").unwrap(),
            type_id: PaneTypeId::new("core.terminal").unwrap(),
            params,
            state: PaneState::default(),
        };
        let opened = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        };
        layout.apply(opened).unwrap();
        assert_eq!(without_retired(layout).1, []);
    }
}
