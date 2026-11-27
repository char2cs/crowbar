use layout::{Command, Layout, Tab};
use protocol::PaneId;

const NEW_TAB_PAGE: &str = "core.newtab";

pub(crate) fn without_retired(mut layout: Layout) -> Layout {
    let panes: Vec<PaneId> = layout
        .tabs()
        .iter()
        .flat_map(Tab::pane_ids)
        .filter(|pane| is_retired(&layout, pane))
        .collect();
    if panes.is_empty() {
        return layout;
    }
    if let Err(error) = layout.apply(Command::ClosePanes { panes }) {
        tracing::warn!(%error, "could not drop the saved New Tab pages");
    }
    layout
}

fn is_retired(
    layout: &Layout,
    pane: &PaneId,
) -> bool {
    let kind = layout.pane(pane).map(|found| found.type_id.as_str());
    kind == Some(NEW_TAB_PAGE)
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::rc::Rc;
    use std::sync::Arc;

    use layout::{Command, Layout, PaneInstance, Tab, TabId};
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use crate::shell::shell_state::ShellState;
    use crate::test_support::{FakeSpace, LAYOUT_PATH, MemoryFiles, mock_host};

    fn open(
        name: &str,
        kind: &str,
    ) -> Command {
        let instance = PaneInstance {
            pane_id: PaneId::new(name).unwrap(),
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default().with("threadId", name).unwrap(),
            state: PaneState::default(),
        };
        Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        }
    }

    fn saved(panes: &[(&str, &str)]) -> Arc<MemoryFiles> {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        for (name, kind) in panes {
            layout.apply(open(name, kind)).unwrap();
        }
        let files = Arc::new(MemoryFiles::default());
        let stored = String::from_utf8(layout::store(&layout).unwrap()).unwrap();
        files.seed(Path::new(LAYOUT_PATH), &stored);
        files
    }

    #[test]
    fn a_saved_new_tab_page_is_closed_on_load() {
        let files = saved(&[("c1", "core.chat"), ("n1", "core.newtab")]);
        let host = mock_host(&Rc::new(webview::MockPlatform::default()));
        let space = Rc::new(FakeSpace::default());
        let shell = ShellState::new(host, files.store(), space).unwrap();
        let panes: Vec<String> = shell
            .layout()
            .tabs()
            .iter()
            .flat_map(Tab::pane_ids)
            .map(|pane| pane.to_string())
            .collect();
        assert_eq!(panes, ["c1"]);
    }
}
